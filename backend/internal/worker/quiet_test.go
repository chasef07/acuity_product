package worker

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type quietTestWork struct {
	*controlledWork
	receipts    atomic.Int32
	claims      atomic.Int32
	maintenance atomic.Int32
	receipt     func() (bool, error)
	claim       func() (func(context.Context) error, bool, error)
	maintain    func() (bool, error)
}

func (work *quietTestWork) ProcessNextReceipt(context.Context) (bool, error) {
	work.receipts.Add(1)
	if work.receipt == nil {
		return false, nil
	}
	return work.receipt()
}

func (work *quietTestWork) ClaimNextCommand(context.Context) (func(context.Context) error, bool, error) {
	work.claims.Add(1)
	if work.claim == nil {
		return nil, false, nil
	}
	return work.claim()
}

func (work *quietTestWork) MaintainOutgoingCallLegs(context.Context) (bool, error) {
	work.maintenance.Add(1)
	if work.maintain == nil {
		return false, nil
	}
	return work.maintain()
}

type quietTestCounts struct{ receipts, claims, maintenance int32 }

func (work *quietTestWork) counts() quietTestCounts {
	return quietTestCounts{work.receipts.Load(), work.claims.Load(), work.maintenance.Load()}
}

func (counts quietTestCounts) since(earlier quietTestCounts) quietTestCounts {
	return quietTestCounts{
		counts.receipts - earlier.receipts,
		counts.claims - earlier.claims,
		counts.maintenance - earlier.maintenance,
	}
}

func (counts quietTestCounts) each() map[string]int32 {
	return map[string]int32{
		"calling receipt polls": counts.receipts,
		"command claims":        counts.claims,
		"maintenance passes":    counts.maintenance,
	}
}

const (
	quietTestAfter    = 2 * time.Minute
	quietTestInterval = 5 * time.Second
)

func newQuietTestRunner(t *testing.T, work *quietTestWork) *Runner {
	t.Helper()
	runner, err := New(Config{
		WorkInterval: 250 * time.Millisecond, WorkTimeout: 10 * time.Second,
		CredentialInterval: 24 * time.Hour, CredentialTimeout: time.Second,
		HealthInterval: 24 * time.Hour, HealthTimeout: time.Second,
		MetricInterval: 24 * time.Hour, MetricTimeout: time.Second,
		ReceiptBatchSize: 8, ReceiptWorkers: 1, RecoveryAndMessagingBatchSize: 1,
		ProviderCommandBatchSize: 8, CommandWorkers: 2,
		IdleBackoffMax: 2 * time.Second, ErrorBackoffMin: time.Second, ErrorBackoffMax: 4 * time.Second,
		QuietAfter: quietTestAfter, QuietInterval: quietTestInterval,
	}, work, &controlledMessagingWork{}, &controlledInteractionWork{}, &countingTaskWork{}, healthyDependency{})
	if err != nil {
		t.Fatal(err)
	}
	runner.jitter = func(delay time.Duration) time.Duration { return delay }
	return runner
}

func runQuietTestRunner(t *testing.T, runner *Runner) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = runner.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
}

func settleIntoQuiet(t *testing.T) {
	t.Helper()
	time.Sleep(quietTestAfter + 2*quietTestInterval)
	synctest.Wait()
}

func TestQuietWorkerPollsEveryLaneAtTheQuietIntervalUntilAnEnqueueWakesIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := captureWorkerLog(t)
		work := &quietTestWork{controlledWork: newControlledWork()}
		runner := newQuietTestRunner(t, work)
		runner.SetWakeListening(true)
		runQuietTestRunner(t, runner)
		settleIntoQuiet(t)

		before := work.counts()
		time.Sleep(time.Minute)
		synctest.Wait()
		for name, got := range work.counts().since(before).each() {
			if got < 11 || got > 13 {
				t.Errorf("%s in one quiet minute = %d, want one per %s", name, got, quietTestInterval)
			}
		}

		before = work.counts()
		runner.Wake()
		synctest.Wait()
		if !strings.Contains(log.String(), "msg=worker_left_quiet cause=enqueue") {
			t.Errorf("leaving quiet on an enqueue was not logged with its cause: %s", log)
		}
		for name, got := range work.counts().since(before).each() {
			if got < 1 {
				t.Errorf("%s after wake = %d, want an immediate poll", name, got)
			}
		}

		before = work.counts()
		time.Sleep(time.Second)
		synctest.Wait()
		for name, got := range work.counts().since(before).each() {
			if got < 4 {
				t.Errorf("%s in the second after wake = %d, want the active %s cadence", name, got, 250*time.Millisecond)
			}
		}
	})
}

func TestWorkerKeepsActivePollingWhileNoWakeListenerIsConnected(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		work := &quietTestWork{controlledWork: newControlledWork()}
		runner := newQuietTestRunner(t, work)
		runQuietTestRunner(t, runner)
		settleIntoQuiet(t)

		before := work.counts()
		time.Sleep(10 * time.Second)
		synctest.Wait()
		for name, got := range work.counts().since(before).each() {
			if got < 39 {
				t.Errorf("%s in 10s without a listener = %d, want the active cadence", name, got)
			}
		}

		runner.SetWakeListening(true)
		settleIntoQuiet(t)
		before = work.counts()
		runner.SetWakeListening(false)
		synctest.Wait()
		for name, got := range work.counts().since(before).each() {
			if got < 1 {
				t.Errorf("%s when the listener dropped = %d, want an immediate poll", name, got)
			}
		}
		time.Sleep(time.Second)
		synctest.Wait()
		for name, got := range work.counts().since(before).each() {
			if got < 4 {
				t.Errorf("%s in the second after the listener dropped = %d, want the active cadence", name, got)
			}
		}
	})
}

func TestWorkFoundByAFallbackPollReturnsEveryLaneToActivePolling(t *testing.T) {
	for _, lane := range []string{"calling receipt", "command claim", "maintenance"} {
		t.Run(lane, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var due atomic.Bool
				work := &quietTestWork{controlledWork: newControlledWork()}
				switch lane {
				case "calling receipt":
					work.receipt = func() (bool, error) { return due.CompareAndSwap(true, false), nil }
				case "command claim":
					work.claim = func() (func(context.Context) error, bool, error) {
						if !due.CompareAndSwap(true, false) {
							return nil, false, nil
						}
						return func(context.Context) error { return nil }, true, nil
					}
				case "maintenance":
					work.maintain = func() (bool, error) { return due.CompareAndSwap(true, false), nil }
				}
				runner := newQuietTestRunner(t, work)
				runner.SetWakeListening(true)
				runQuietTestRunner(t, runner)
				settleIntoQuiet(t)

				due.Store(true)
				for due.Load() {
					time.Sleep(250 * time.Millisecond)
					synctest.Wait()
				}
				before := work.counts()
				time.Sleep(time.Second)
				synctest.Wait()
				for name, got := range work.counts().since(before).each() {
					if got < 3 {
						t.Errorf("%s in the second after a fallback poll found work = %d, want the active cadence", name, got)
					}
				}
			})
		})
	}
}

func TestWakeDoesNotBypassErrorBackoffInAnyLane(t *testing.T) {
	failure := errors.New("synthetic interruption")
	for _, lane := range []string{"calling receipt", "command claim", "maintenance"} {
		t.Run(lane, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				work := &quietTestWork{controlledWork: newControlledWork()}
				failed := &work.receipts
				switch lane {
				case "calling receipt":
					work.receipt = func() (bool, error) { return false, failure }
				case "command claim":
					work.claim = func() (func(context.Context) error, bool, error) { return nil, false, failure }
					failed = &work.claims
				case "maintenance":
					work.maintain = func() (bool, error) { return false, failure }
					failed = &work.maintenance
				}
				runner := newQuietTestRunner(t, work)
				runner.SetWakeListening(true)
				runQuietTestRunner(t, runner)
				settleIntoQuiet(t)
				time.Sleep(2 * time.Second)
				synctest.Wait()

				before := failed.Load()
				runner.Wake()
				synctest.Wait()
				if got := failed.Load() - before; got != 0 {
					t.Fatalf("wake retried the failing %s lane %d times before its error backoff", lane, got)
				}
			})
		})
	}
}

func TestMaintenanceRunsOnlyOnItsOwnTimerNotOnOtherTickers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		work := &quietTestWork{controlledWork: newControlledWork()}
		runner := newQuietTestRunner(t, work)
		runner.config.CredentialInterval = 300 * time.Millisecond
		runner.config.HealthInterval = 300 * time.Millisecond
		runner.config.MetricInterval = 300 * time.Millisecond
		runner.SetWakeListening(true)
		runQuietTestRunner(t, runner)
		settleIntoQuiet(t)

		before := work.maintenance.Load()
		time.Sleep(time.Minute)
		synctest.Wait()
		if got := work.maintenance.Load() - before; got < 11 || got > 13 {
			t.Fatalf("maintenance passes in one quiet minute with busy tickers = %d, want one per %s", got, quietTestInterval)
		}
	})
}

func TestQuietPollingNeedsBothLimits(t *testing.T) {
	for _, config := range []Config{
		{QuietAfter: time.Minute},
		{QuietInterval: time.Second},
		{QuietAfter: -time.Minute, QuietInterval: time.Minute},
		{QuietAfter: time.Minute, QuietInterval: time.Millisecond},
	} {
		base := Config{
			WorkInterval: 250 * time.Millisecond, WorkTimeout: time.Second,
			CredentialInterval: time.Hour, CredentialTimeout: time.Second,
			HealthInterval: time.Hour, HealthTimeout: time.Second,
			ReceiptBatchSize: 1, RecoveryAndMessagingBatchSize: 1,
			ProviderCommandBatchSize: 1, CommandWorkers: 1,
		}
		base.QuietAfter, base.QuietInterval = config.QuietAfter, config.QuietInterval
		if _, err := New(base, newControlledWork(), &controlledMessagingWork{}, &controlledInteractionWork{}, &countingTaskWork{}, healthyDependency{}); err == nil {
			t.Errorf("quiet limits %s/%s were accepted", config.QuietAfter, config.QuietInterval)
		}
	}
}

func TestWorkProcessedBeforeALaneErrorStillReturnsTheWorkerToActivePolling(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var due atomic.Int32
		work := &quietTestWork{controlledWork: newControlledWork()}
		work.receipt = func() (bool, error) {
			switch due.Add(-1) {
			case 1:
				return true, nil
			case 0:
				return false, errors.New("synthetic receipt interruption")
			default:
				return false, nil
			}
		}
		runner := newQuietTestRunner(t, work)
		runner.SetWakeListening(true)
		runQuietTestRunner(t, runner)
		settleIntoQuiet(t)

		due.Store(2)
		for due.Load() > 0 {
			time.Sleep(250 * time.Millisecond)
			synctest.Wait()
		}
		before := work.maintenance.Load()
		time.Sleep(time.Second)
		synctest.Wait()
		if got := work.maintenance.Load() - before; got < 3 {
			t.Fatalf("maintenance passes in the second after a partly failed batch = %d, want the active cadence", got)
		}
	})
}
