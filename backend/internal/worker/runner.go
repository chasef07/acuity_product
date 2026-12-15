package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"
)

type CallingWork interface {
	ProcessNextReceipt(context.Context) (bool, error)
	ReportReceiptQueue(context.Context) error
	ClaimNextCommand(context.Context) (func(context.Context) error, bool, error)
	ProcessNextCredentialReconciliation(context.Context) (bool, error)
	ProcessNextRecordingReconciliation(context.Context) (bool, error)
	ProcessNextRecordingRetention(context.Context) (bool, error)
	MaintainOutgoingCallLegs(context.Context) (bool, error)
	ExpireDispositions(context.Context) (int, error)
	ExpireStaffTransfers(context.Context) (int, error)
	ReconcileCredentials(context.Context) error
}

type MessagingWork interface {
	ProcessNextReceipt(context.Context) (bool, error)
	QueueNextTaskAcknowledgement(context.Context) (bool, error)
	ProcessNextCommand(context.Context) (bool, error)
	RecoverInterruptedCommands(context.Context) error
	ReconcileNextCommand(context.Context) (bool, error)
	ProcessNextAttachment(context.Context) (bool, error)
	ExpirePendingAttachments(context.Context) error
}

type InteractionWork interface {
	ProcessNextReceipt(context.Context) (bool, error)
	ProjectNextAnalyticsFacts(context.Context) (bool, error)
}

type TaskWork interface {
	ExpireTextReviews(context.Context) (int, error)
}

type Dependency interface {
	Ping(context.Context) error
}

type Config struct {
	WorkInterval                  time.Duration
	WorkTimeout                   time.Duration
	CredentialInterval            time.Duration
	CredentialTimeout             time.Duration
	HealthInterval                time.Duration
	HealthTimeout                 time.Duration
	MetricInterval                time.Duration
	MetricTimeout                 time.Duration
	ReceiptBatchSize              int
	ReceiptWorkers                int
	RecoveryAndMessagingBatchSize int
	ProviderCommandBatchSize      int
	CommandWorkers                int
	IdleBackoffMax                time.Duration
	ErrorBackoffMin               time.Duration
	ErrorBackoffMax               time.Duration
	QuietAfter                    time.Duration
	QuietInterval                 time.Duration
}

type Runner struct {
	config       Config
	work         CallingWork
	messages     MessagingWork
	interactions InteractionWork
	tasks        TaskWork
	dependency   Dependency
	jitter       func(time.Duration) time.Duration
	wait         func(context.Context, time.Duration) bool
	commandReady chan struct{}
	activity     activity
}

type activity struct {
	mu        sync.Mutex
	listening bool
	last      time.Time
	wake      chan struct{}
}

func New(
	config Config,
	work CallingWork,
	messages MessagingWork,
	interactions InteractionWork,
	tasks TaskWork,
	dependency Dependency,
) (*Runner, error) {
	if work == nil || messages == nil || interactions == nil || tasks == nil || dependency == nil {
		return nil, fmt.Errorf("worker dependencies are required")
	}
	if config.WorkInterval <= 0 ||
		config.WorkTimeout <= 0 ||
		config.CredentialInterval <= 0 ||
		config.CredentialTimeout <= 0 ||
		config.HealthInterval <= 0 ||
		config.HealthTimeout <= 0 ||
		config.ReceiptBatchSize <= 0 ||
		config.ReceiptWorkers < 0 ||
		config.RecoveryAndMessagingBatchSize <= 0 ||
		config.ProviderCommandBatchSize <= 0 ||
		config.CommandWorkers <= 0 {
		return nil, fmt.Errorf("positive worker limits are required")
	}
	if config.ReceiptWorkers == 0 {
		config.ReceiptWorkers = 1
	}
	if config.ErrorBackoffMin == 0 {
		config.ErrorBackoffMin = config.WorkInterval
	}
	if config.IdleBackoffMax == 0 {
		config.IdleBackoffMax = 2 * time.Second
		if config.WorkInterval > config.IdleBackoffMax {
			config.IdleBackoffMax = config.WorkInterval
		}
	}
	if config.ErrorBackoffMax == 0 {
		config.ErrorBackoffMax = 10 * time.Second
		if config.ErrorBackoffMin > config.ErrorBackoffMax {
			config.ErrorBackoffMax = config.ErrorBackoffMin
		}
	}
	if config.MetricInterval == 0 {
		config.MetricInterval = 30 * time.Second
	}
	if config.MetricTimeout == 0 {
		config.MetricTimeout = config.HealthTimeout
	}
	if config.IdleBackoffMax < config.WorkInterval ||
		config.ErrorBackoffMin < 0 ||
		config.ErrorBackoffMax < config.ErrorBackoffMin {
		return nil, fmt.Errorf("valid worker backoff bounds are required")
	}
	if (config.QuietAfter == 0) != (config.QuietInterval == 0) ||
		config.QuietAfter < 0 ||
		(config.QuietInterval != 0 && config.QuietInterval < config.IdleBackoffMax) {
		return nil, fmt.Errorf("quiet polling needs a positive quiet period and an interval no shorter than the idle backoff")
	}
	if config.MetricInterval < 0 || config.MetricTimeout < 0 {
		return nil, fmt.Errorf("positive worker metric limits are required")
	}
	runner := &Runner{
		config:       config,
		work:         work,
		messages:     messages,
		interactions: interactions,
		tasks:        tasks,
		dependency:   dependency,
		jitter:       equalJitter,
		wait:         wait,
		commandReady: make(chan struct{}, 1),
	}
	return runner, nil
}

func (runner *Runner) Wake() {
	runner.markActive("enqueue")
}

func (runner *Runner) SetWakeListening(listening bool) {
	runner.recordActivity("wake_listener", &listening)
}

func (runner *Runner) markActive(cause string) {
	runner.recordActivity(cause, nil)
}

func (runner *Runner) recordActivity(cause string, listening *bool) {
	state := &runner.activity
	state.mu.Lock()
	now := time.Now()
	wasQuiet := runner.quietAt(now)
	if listening != nil {
		state.listening = *listening
	}
	state.last = now
	if wasQuiet && state.wake != nil {
		close(state.wake)
		state.wake = nil
	}
	state.mu.Unlock()
	if wasQuiet {
		slog.Info("worker_left_quiet", "cause", cause)
	}
}

func (runner *Runner) quietAt(now time.Time) bool {
	return runner.config.QuietInterval > 0 &&
		runner.activity.listening &&
		now.Sub(runner.activity.last) >= runner.config.QuietAfter
}

func (runner *Runner) quiet() bool {
	runner.activity.mu.Lock()
	defer runner.activity.mu.Unlock()
	return runner.quietAt(time.Now())
}

func (runner *Runner) wakeSignal() <-chan struct{} {
	state := &runner.activity
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.wake == nil {
		state.wake = make(chan struct{})
	}
	return state.wake
}

func (runner *Runner) waitForNextPoll(
	ctx context.Context,
	delay time.Duration,
	wake <-chan struct{},
) bool {
	if wake == nil || !runner.quiet() {
		return runner.wait(ctx, delay)
	}
	timer := time.NewTimer(max(delay, runner.config.QuietInterval))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-wake:
		return true
	case <-timer.C:
		return true
	}
}

func (runner *Runner) Run(ctx context.Context) error {
	var lanes sync.WaitGroup
	lanes.Add(11)

	go func() {
		defer lanes.Done()
		runner.runCallingReceipts(ctx)
	}()
	go func() {
		defer lanes.Done()
		runner.runProviderCommands(ctx)
	}()
	go func() {
		defer lanes.Done()
		runner.runQueueLane(
			ctx,
			runner.config.ReceiptBatchSize,
			"messaging_receipt_processing_failed",
			runner.messages.ProcessNextReceipt,
		)
	}()
	go func() {
		defer lanes.Done()
		runner.runQueueLane(
			ctx,
			runner.config.RecoveryAndMessagingBatchSize,
			"messaging_command_processing_failed",
			runner.processNextMessageCommand,
		)
	}()
	go func() {
		defer lanes.Done()
		runner.runQueueLane(
			ctx,
			runner.config.ReceiptBatchSize,
			"ai_interaction_receipt_processing_failed",
			runner.interactions.ProcessNextReceipt,
		)
	}()
	go func() {
		defer lanes.Done()
		runner.runMaintenanceLane(ctx)
	}()
	go func() {
		defer lanes.Done()
		runner.runQueueLane(ctx, 1, "background_reconciliation_failed", runner.reconcileBackgroundWork)
	}()
	go func() {
		defer lanes.Done()
		runner.runQueueLane(ctx, 1, "messaging_attachment_processing_failed", runner.messages.ProcessNextAttachment)
	}()
	go func() {
		defer lanes.Done()
		runner.runQueueLaneWithIdleMaximum(ctx, 1, "recording_retention_failed", runner.work.ProcessNextRecordingRetention, time.Minute, false)
	}()
	go func() {
		defer lanes.Done()
		runner.runQueueLaneWithIdleMaximum(ctx, 1, "ai_analytics_facts_projection_failed", runner.interactions.ProjectNextAnalyticsFacts, runner.config.IdleBackoffMax, true)
	}()
	go func() {
		defer lanes.Done()
		runner.runCleanupLane(ctx)
	}()
	lanes.Wait()
	return nil
}

func (runner *Runner) runCallingReceipts(ctx context.Context) {
	var workers sync.WaitGroup
	for range runner.config.ReceiptWorkers {
		workers.Go(func() {
			runner.runQueueLaneWithIdleMaximum(
				ctx,
				runner.config.ReceiptBatchSize,
				"provider_receipt_processing_failed",
				runner.processNextCallingReceipt,
				runner.config.WorkInterval,
				true,
			)
		})
	}
	workers.Wait()
}

func (runner *Runner) notifyProviderCommands() {
	select {
	case runner.commandReady <- struct{}{}:
	default:
	}
}

func (runner *Runner) processNextCallingReceipt(ctx context.Context) (bool, error) {
	processed, err := runner.work.ProcessNextReceipt(ctx)
	if processed && err == nil {
		runner.notifyProviderCommands()
	}
	return processed, err
}

func (runner *Runner) runProviderCommands(ctx context.Context) {
	commands := make(chan func(context.Context) error)
	available := make(chan struct{}, runner.config.CommandWorkers)
	for range runner.config.CommandWorkers {
		available <- struct{}{}
	}

	var executors sync.WaitGroup
	executors.Add(runner.config.CommandWorkers)
	for range runner.config.CommandWorkers {
		go func() {
			defer executors.Done()
			runner.runProviderCommandExecutor(ctx, commands, available)
		}()
	}

	runner.coordinateProviderCommands(ctx, commands, available)
	close(commands)
	executors.Wait()
}

func (runner *Runner) coordinateProviderCommands(
	ctx context.Context,
	commands chan<- func(context.Context) error,
	available chan struct{},
) {
	backoff := newFailureBackoff(
		runner.config.ErrorBackoffMin,
		runner.config.ErrorBackoffMax,
	)
	for ctx.Err() == nil {
		wake := runner.wakeSignal()
		failed := false
		claimedCount := 0
		for range runner.config.ProviderCommandBatchSize {
			select {
			case <-ctx.Done():
				return
			case <-available:
			}

			select {
			case <-runner.commandReady:
			default:
			}

			command, claimed, err := runCommandClaim(
				ctx,
				runner.config.WorkTimeout,
				runner.work.ClaimNextCommand,
			)
			if err != nil {
				available <- struct{}{}
				warn(ctx, "provider_command_claim_failed", err)
				failed = true
				break
			}
			backoff.reset()
			if !claimed {
				available <- struct{}{}
				break
			}
			if command == nil {
				available <- struct{}{}
				warn(ctx, "provider_command_claim_failed", errors.New("claimed provider command has no effect"))
				failed = true
				break
			}
			select {
			case <-ctx.Done():
				available <- struct{}{}
				return
			case commands <- command:
				claimedCount++
			}
		}

		delay := runner.config.WorkInterval
		if claimedCount == runner.config.ProviderCommandBatchSize {
			delay = 0
		}
		if failed {
			delay = backoff.fail(runner.jitter)
		}
		if claimedCount > 0 {
			runner.markActive("work_found")
		}
		if !failed && delay > 0 && runner.commandReady != nil {
			if !runner.waitForProviderCommandHint(ctx, delay, wake) {
				return
			}
			continue
		}
		if !runner.wait(ctx, delay) {
			return
		}
	}
}

func (runner *Runner) waitForProviderCommandHint(
	ctx context.Context,
	delay time.Duration,
	wake <-chan struct{},
) bool {
	if runner.quiet() {
		delay = max(delay, runner.config.QuietInterval)
	} else {
		wake = nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-runner.commandReady:
		return true
	case <-wake:
		return true
	case <-timer.C:
		return true
	}
}

func (runner *Runner) runProviderCommandExecutor(
	ctx context.Context,
	commands <-chan func(context.Context) error,
	available chan<- struct{},
) {
	backoff := newFailureBackoff(
		runner.config.ErrorBackoffMin,
		runner.config.ErrorBackoffMax,
	)
	for {
		select {
		case <-ctx.Done():
			return
		case command, ok := <-commands:
			if !ok {
				return
			}
			err := runWork(ctx, runner.config.WorkTimeout, command)
			if err == nil {
				backoff.reset()
			} else {
				warn(ctx, "provider_command_processing_failed", err)
				if !runner.wait(ctx, backoff.fail(runner.jitter)) {
					available <- struct{}{}
					return
				}
			}
			available <- struct{}{}
			if err == nil {
				runner.notifyProviderCommands()
			}
		}
	}
}

func (runner *Runner) processNextMessageCommand(ctx context.Context) (bool, error) {
	queued, err := runner.messages.QueueNextTaskAcknowledgement(ctx)
	if err != nil {
		return false, err
	}
	processed, err := runner.messages.ProcessNextCommand(ctx)
	return queued || processed, err
}

func (runner *Runner) runQueueLane(
	ctx context.Context,
	batchSize int,
	failureEvent string,
	process func(context.Context) (bool, error),
) {
	runner.runQueueLaneWithIdleMaximum(
		ctx,
		batchSize,
		failureEvent,
		process,
		runner.config.IdleBackoffMax,
		false,
	)
}

func (runner *Runner) runQueueLaneWithIdleMaximum(
	ctx context.Context,
	batchSize int,
	failureEvent string,
	process func(context.Context) (bool, error),
	idleMaximum time.Duration,
	continueAfterFullBatch bool,
) {
	runner.runQueueLaneWithLimits(ctx, batchSize, failureEvent, process, idleMaximum, continueAfterFullBatch, runner.config.WorkTimeout)
}

func (runner *Runner) runQueueLaneWithLimits(
	ctx context.Context, batchSize int, failureEvent string,
	process func(context.Context) (bool, error), idleMaximum time.Duration,
	continueAfterFullBatch bool, workTimeout time.Duration,
) {
	backoff := newFailureBackoff(
		runner.config.ErrorBackoffMin,
		runner.config.ErrorBackoffMax,
	)
	if idleMaximum < runner.config.WorkInterval {
		idleMaximum = runner.config.WorkInterval
	}
	idleBackoff := newFailureBackoff(runner.config.WorkInterval, idleMaximum)
	for ctx.Err() == nil {
		wake := runner.wakeSignal()
		failed := false
		processedCount := 0
		for range batchSize {
			processed, err := runBoolWork(
				ctx,
				workTimeout,
				process,
			)
			if err != nil {
				warn(ctx, failureEvent, err)
				failed = true
				break
			}
			backoff.reset()
			if !processed {
				break
			}
			processedCount++
		}
		if processedCount > 0 {
			runner.markActive("work_found")
		}
		delay := runner.config.WorkInterval
		if failed {
			idleBackoff.reset()
			delay = backoff.fail(runner.jitter)
			wake = nil
		} else if processedCount > 0 {
			idleBackoff.reset()
			if continueAfterFullBatch && processedCount == batchSize {
				delay = 0
			}
		} else {
			delay = idleBackoff.step()
		}
		if !runner.waitForNextPoll(ctx, delay, wake) {
			return
		}
	}
}

func (runner *Runner) runMaintenanceLane(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	runner.reportReceiptQueue(ctx)
	backoff := newFailureBackoff(
		runner.config.ErrorBackoffMin,
		runner.config.ErrorBackoffMax,
	)
	delay, wake := runner.runMaintenanceAndDelay(ctx, backoff)
	if ctx.Err() != nil {
		return
	}

	workTimer := time.NewTimer(delay)
	defer workTimer.Stop()
	credentialTicker := time.NewTicker(runner.config.CredentialInterval)
	defer credentialTicker.Stop()
	healthTicker := time.NewTicker(runner.config.HealthInterval)
	defer healthTicker.Stop()
	metricTicker := time.NewTicker(runner.config.MetricInterval)
	defer metricTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-workTimer.C:
		case <-wake:
		case <-credentialTicker.C:
			runner.reconcileCredentials(ctx)
			continue
		case <-healthTicker.C:
			runner.checkDependency(ctx)
			continue
		case <-metricTicker.C:
			runner.reportReceiptQueue(ctx)
			continue
		}
		delay, wake = runner.runMaintenanceAndDelay(ctx, backoff)
		if ctx.Err() != nil {
			return
		}
		workTimer.Reset(delay)
	}
}

func (runner *Runner) runMaintenanceAndDelay(
	ctx context.Context,
	backoff *failureBackoff,
) (time.Duration, <-chan struct{}) {
	wake := runner.wakeSignal()
	progressed, failed := runner.runMaintenance(ctx)
	if progressed {
		runner.markActive("work_found")
	}
	if failed {
		return backoff.fail(runner.jitter), nil
	}
	backoff.reset()
	if runner.quiet() {
		return runner.config.QuietInterval, wake
	}
	return runner.config.WorkInterval, nil
}

func (runner *Runner) runMaintenance(ctx context.Context) (progressed, failed bool) {
	maintained, err := runBoolWork(ctx, runner.config.WorkTimeout, runner.work.MaintainOutgoingCallLegs)
	if err != nil {
		warn(ctx, "outgoing_call_leg_maintenance_failed", err)
		failed = true
	}
	progressed = maintained
	if ctx.Err() != nil {
		return progressed, failed
	}
	dispositions, err := runCountWork(ctx, runner.config.WorkTimeout, runner.work.ExpireDispositions)
	if err != nil {
		warn(ctx, "calling_disposition_expiry_failed", err)
		failed = true
	}
	progressed = progressed || dispositions > 0
	if ctx.Err() != nil {
		return progressed, failed
	}
	transfers, err := runCountWork(ctx, runner.config.WorkTimeout, runner.work.ExpireStaffTransfers)
	if err != nil {
		warn(ctx, "calling_staff_transfer_expiry_failed", err)
		failed = true
	}
	progressed = progressed || transfers > 0
	if ctx.Err() != nil {
		return progressed, failed
	}
	expired, err := runCountWork(ctx, runner.config.WorkTimeout, runner.tasks.ExpireTextReviews)
	if err != nil {
		warn(ctx, "text_review_expiry_failed", err)
		failed = true
	}
	if expired > 0 {
		slog.Info("text_reviews_expired", "count", expired)
	}
	return progressed || expired > 0, failed
}

func (runner *Runner) reconcileBackgroundWork(ctx context.Context) (bool, error) {
	var failures error
	if err := runner.messages.RecoverInterruptedCommands(ctx); err != nil {
		failures = fmt.Errorf("message command recovery: %w", err)
	}
	progressed := false
	for _, operation := range []struct {
		name string
		run  func(context.Context) (bool, error)
	}{
		{"recording reconciliation", runner.work.ProcessNextRecordingReconciliation},
		{"credential reconciliation", runner.work.ProcessNextCredentialReconciliation},
		{"message reconciliation", runner.messages.ReconcileNextCommand},
	} {
		if ctx.Err() != nil {
			return progressed, errors.Join(failures, ctx.Err())
		}
		processed, err := operation.run(ctx)
		if err != nil {
			failures = errors.Join(failures, fmt.Errorf("%s: %w", operation.name, err))
		}
		progressed = progressed || processed
	}
	return progressed, failures
}

const cleanupInterval = 5 * time.Second

func (runner *Runner) runCleanupLane(ctx context.Context) {
	backoff := newFailureBackoff(runner.config.ErrorBackoffMin, runner.config.ErrorBackoffMax)
	for ctx.Err() == nil {
		failed := false
		if err := runWork(ctx, runner.config.WorkTimeout, runner.messages.ExpirePendingAttachments); err != nil {
			warn(ctx, "messaging_attachment_expiry_failed", err)
			failed = true
		}
		delay := cleanupInterval
		if failed {
			delay = max(delay, backoff.fail(runner.jitter))
		} else {
			backoff.reset()
		}
		if !runner.wait(ctx, delay) {
			return
		}
	}
}

func (runner *Runner) reconcileCredentials(ctx context.Context) {
	if err := runWork(
		ctx,
		runner.config.CredentialTimeout,
		runner.work.ReconcileCredentials,
	); err != nil {
		warn(ctx, "calling_credential_reconciliation_failed", err)
	}
}

func (runner *Runner) checkDependency(ctx context.Context) {
	if err := runWork(ctx, runner.config.HealthTimeout, runner.dependency.Ping); err != nil {
		warn(ctx, "worker_dependency_unavailable", err)
	}
}

func (runner *Runner) reportReceiptQueue(ctx context.Context) {
	if err := runWork(
		ctx,
		runner.config.MetricTimeout,
		runner.work.ReportReceiptQueue,
	); err != nil {
		warn(ctx, "provider_receipt_queue_observation_failed", err)
	}
}

func runWork(
	ctx context.Context,
	timeout time.Duration,
	work func(context.Context) error,
) error {
	workContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return work(workContext)
}

func runBoolWork(
	ctx context.Context,
	timeout time.Duration,
	work func(context.Context) (bool, error),
) (bool, error) {
	workContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return work(workContext)
}

func runCommandClaim(
	ctx context.Context,
	timeout time.Duration,
	claim func(context.Context) (func(context.Context) error, bool, error),
) (func(context.Context) error, bool, error) {
	workContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return claim(workContext)
}

func runCountWork(
	ctx context.Context,
	timeout time.Duration,
	work func(context.Context) (int, error),
) (int, error) {
	workContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return work(workContext)
}

func warn(ctx context.Context, event string, err error) {
	if ctx.Err() == nil {
		slog.Warn(event, "error", err)
	}
}

func wait(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

type failureBackoff struct {
	min  time.Duration
	max  time.Duration
	next time.Duration
}

func newFailureBackoff(minimum, maximum time.Duration) *failureBackoff {
	return &failureBackoff{min: minimum, max: maximum, next: minimum}
}

func (backoff *failureBackoff) fail(
	jitter func(time.Duration) time.Duration,
) time.Duration {
	return jitter(backoff.step())
}

func (backoff *failureBackoff) step() time.Duration {
	delay := backoff.next
	if backoff.next < backoff.max {
		if backoff.next > backoff.max/2 {
			backoff.next = backoff.max
		} else {
			backoff.next *= 2
		}
	}
	return delay
}

func (backoff *failureBackoff) reset() {
	backoff.next = backoff.min
}

func equalJitter(delay time.Duration) time.Duration {
	minimum := delay/2 + delay%2
	spread := delay - minimum
	if spread == 0 {
		return delay
	}
	return minimum + time.Duration(rand.Int64N(int64(spread)+1))
}
