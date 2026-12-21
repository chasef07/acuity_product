package humancalling

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/observability"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const providerResultWriteTimeout = 5 * time.Second

func (m *Module) processCommand(
	ctx context.Context,
	commandID string,
) (ProviderResult, error) {
	claim, err := m.claimCallLegCommand(ctx, commandID)
	if err != nil {
		return ProviderResult{}, err
	}
	return m.executeCallLegCommand(ctx, claim)
}

const activeCallLaneCommand = `(active.state = 'SENDING' OR (
	active.state = 'AMBIGUOUS'
	AND active.action NOT IN ('START_RING_WINDOW', 'STOP_RING_WINDOW')
))`

const nextCallLegCommandQuery = `
	WITH call_candidate AS MATERIALIZED (
		SELECT command.id, command.call_leg_id, command.created_at, command.action
		FROM human_calling_provider_commands command
		JOIN human_calling_calls call ON call.id = command.call_id
		WHERE command.call_id IS NOT NULL
			AND command.state = 'PENDING'
			AND command.next_attempt_at <= $1
			AND command.action <> 'CREATE_JWT'
			AND (
				command.depends_on_command_id IS NULL
				OR EXISTS (
					SELECT 1 FROM human_calling_provider_commands dependency
					WHERE dependency.id = command.depends_on_command_id
						AND dependency.state IN ('SENT', 'RECONCILED')
				)
			)
			AND NOT EXISTS (
				SELECT 1 FROM human_calling_provider_commands active
				WHERE active.call_id = call.id
					AND ` + activeCallLaneCommand + `
					AND (
						command.action <> 'DIAL_STAFF'
						OR active.action <> 'DIAL_STAFF'
						OR command.call_leg_id IS NULL
						OR active.call_leg_id IS NULL
						OR active.call_leg_id = command.call_leg_id
					)
			)
		ORDER BY command.next_attempt_at, command.created_at, command.id
		FOR UPDATE OF call SKIP LOCKED
		LIMIT 1
	),
	global_candidate AS MATERIALIZED (
		SELECT command.id, command.call_leg_id, command.created_at, command.action
		FROM human_calling_provider_commands command
		WHERE command.call_id IS NULL
			AND command.state = 'PENDING'
			AND command.next_attempt_at <= $1
			AND command.action <> 'CREATE_JWT'
			AND (
				command.depends_on_command_id IS NULL
				OR EXISTS (
					SELECT 1 FROM human_calling_provider_commands dependency
					WHERE dependency.id = command.depends_on_command_id
						AND dependency.state IN ('SENT', 'RECONCILED')
				)
			)
		ORDER BY command.created_at, command.id
		FOR UPDATE SKIP LOCKED
		LIMIT 1
	)
	SELECT candidate.id::text, COALESCE(candidate.call_leg_id::text, ''),
		candidate.action, candidate.created_at
	FROM (
		SELECT id, call_leg_id, created_at, action FROM call_candidate
		UNION ALL
		SELECT id, call_leg_id, created_at, action FROM global_candidate
	) candidate
	ORDER BY candidate.created_at, candidate.id
	LIMIT 1
`

type claimedProviderCommand struct {
	id          string
	action      CommandAction
	createdAt   time.Time
	attempts    int
	committedAt time.Time
}

func (m *Module) observeCommandClaim(
	claim claimedProviderCommand,
	started time.Time,
	ok bool,
	err error,
) {
	if !ok && err == nil {
		return
	}
	outcome := observability.CommandStageSucceeded
	if err != nil {
		outcome = observability.CommandStageFailed
	}
	m.recordCommandStage(claim.action, observability.CommandStageClaim, outcome, m.now().Sub(started))
	if ok && err == nil && claim.attempts == 1 {
		m.recordCommandStage(claim.action, observability.CommandStageCreatedToFirstClaim, observability.CommandStageSucceeded, claim.committedAt.Sub(claim.createdAt))
	}
}

func (m *Module) claimNextCallLegCommand(
	ctx context.Context,
) (claim claimedProviderCommand, ok bool, err error) {
	started := m.now()
	defer func() { m.observeCommandClaim(claim, started, ok, err) }()
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return claim, false, fmt.Errorf("begin provider command claim: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for {
		var callLegID string
		err = tx.QueryRow(ctx, nextCallLegCommandQuery, m.now()).Scan(
			&claim.id, &callLegID, &claim.action, &claim.createdAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			if err := tx.Commit(ctx); err != nil {
				return claim, false, err
			}
			return claim, false, nil
		}
		if err != nil {
			return claim, false, fmt.Errorf("select provider command: %w", err)
		}
		if callLegID != "" {
			var lockedCallLegID string
			if err := tx.QueryRow(ctx, `
				SELECT id::text FROM human_calling_call_legs
				WHERE id = $1
				FOR UPDATE
			`, callLegID).Scan(&lockedCallLegID); err != nil {
				return claim, false, fmt.Errorf("lock provider command CallLeg: %w", err)
			}
		}
		err = tx.QueryRow(ctx, `
			UPDATE human_calling_provider_commands
			SET state = 'SENDING', attempts = attempts + 1, updated_at = $2
			WHERE id = $1 AND state = 'PENDING'
			RETURNING attempts
		`, claim.id, m.now()).Scan(&claim.attempts)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return claim, false, fmt.Errorf("claim provider command: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return claim, false, fmt.Errorf("commit provider command claim: %w", err)
		}
		claim.committedAt = m.now()
		return claim, true, nil
	}
}

func (m *Module) claimCallLegCommand(
	ctx context.Context,
	commandID string,
) (claim claimedProviderCommand, err error) {
	started := m.now()
	defer func() { m.observeCommandClaim(claim, started, err == nil, err) }()
	claim.id = commandID
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return claim, fmt.Errorf("begin committed provider command claim: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var callID, callLegID string
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(call_id::text, ''), COALESCE(call_leg_id::text, ''),
			action, created_at
		FROM human_calling_provider_commands
		WHERE id = $1 AND state = 'PENDING'
	`, commandID).Scan(&callID, &callLegID, &claim.action, &claim.createdAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return claim, ErrConflict
		}
		return claim, fmt.Errorf("read committed provider command claim: %w", err)
	}
	if callID != "" {
		if err := tx.QueryRow(ctx, `
			SELECT id FROM human_calling_calls WHERE id = $1 FOR UPDATE
		`, callID).Scan(&callID); err != nil {
			return claim, fmt.Errorf("lock provider command Call: %w", err)
		}
	}
	if callLegID != "" {
		var lockedCallLegID string
		if err := tx.QueryRow(ctx, `
			SELECT id::text FROM human_calling_call_legs
			WHERE id = $1 AND call_id = $2
			FOR UPDATE
		`, callLegID, callID).Scan(&lockedCallLegID); err != nil {
			return claim, fmt.Errorf("lock provider command CallLeg: %w", err)
		}
	}
	err = tx.QueryRow(ctx, `
		UPDATE human_calling_provider_commands
		SET state = 'SENDING', attempts = attempts + 1, updated_at = $2
		WHERE id = $1 AND state = 'PENDING'
			AND NOT EXISTS (
				SELECT 1 FROM human_calling_provider_commands active
				WHERE active.call_id = human_calling_provider_commands.call_id
					AND active.id <> human_calling_provider_commands.id
					AND `+activeCallLaneCommand+`
			)
		RETURNING attempts
	`, commandID, m.now()).Scan(&claim.attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return claim, ErrConflict
	}
	if err != nil {
		return claim, fmt.Errorf("claim committed provider command: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return claim, fmt.Errorf("commit provider command claim: %w", err)
	}
	claim.committedAt = m.now()
	return claim, nil
}

func (m *Module) executeCallLegCommand(
	ctx context.Context,
	claim claimedProviderCommand,
) (ProviderResult, error) {
	dispatched := false
	defer func() {
		if !dispatched {
			m.recordCommandStage(claim.action, observability.CommandStageClaimToDispatch, observability.CommandStageFailed, m.now().Sub(claim.committedAt))
		}
	}()
	var command ProviderCommand
	var encoded []byte
	if err := m.database.QueryRow(ctx, `
		SELECT id::text, COALESCE(call_leg_id::text, ''),
			COALESCE(peer_call_leg_id::text, ''), action,
			COALESCE(target_id, ''), payload, created_at
		FROM human_calling_provider_commands
		WHERE id = $1 AND state = 'SENDING'
	`, claim.id).Scan(
		&command.ID,
		&command.CallLegID,
		&command.PeerCallLegID,
		&command.Action,
		&command.TargetID,
		&encoded,
		&command.createdAt,
	); err != nil {
		return ProviderResult{}, fmt.Errorf("load provider command: %w", err)
	}
	if err := json.Unmarshal(encoded, &command.Payload); err != nil {
		return ProviderResult{}, fmt.Errorf("decode provider command: %w", err)
	}
	if m.provider == nil {
		return ProviderResult{}, fmt.Errorf("provider is unavailable")
	}
	claimedAt := m.now()
	dispatched = true
	m.recordCommandStage(command.Action, observability.CommandStageClaimToDispatch, observability.CommandStageSucceeded, claimedAt.Sub(claim.committedAt))
	result, executeErr := m.provider.Execute(ctx, command)
	providerCompletedAt := m.now()
	providerOutcome := observability.CommandStageSucceeded
	if executeErr != nil && !hangupTargetAlreadyGone(command, executeErr) {
		providerOutcome = observability.CommandStageFailed
	}
	m.recordCommandStage(command.Action, observability.CommandStageProvider, providerOutcome, providerCompletedAt.Sub(claimedAt))
	persisted := false
	persistCompletedAt := time.Time{}
	defer func() {
		outcome := observability.CommandStageFailed
		if persisted {
			outcome = observability.CommandStageSucceeded
		}
		if persistCompletedAt.IsZero() {
			persistCompletedAt = m.now()
		}
		m.recordCommandStage(command.Action, observability.CommandStagePersist, outcome, persistCompletedAt.Sub(providerCompletedAt))
	}()
	persistCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		providerResultWriteTimeout,
	)
	defer cancel()
	if err := m.finishCallLegCommand(persistCtx, command, result, executeErr); err != nil {
		err = illegalCallTransition(err)
		if errors.Is(err, ErrIllegalCallTransition) {
			err = m.failIllegalCommandResult(persistCtx, command, claimedAt, err)
		}
		return ProviderResult{}, err
	}
	var state string
	if err := m.database.QueryRow(persistCtx, `
		SELECT state FROM human_calling_provider_commands WHERE id = $1
	`, command.ID).Scan(&state); err != nil {
		return ProviderResult{}, fmt.Errorf("read durable provider command result: %w", err)
	}
	persisted = true
	persistCompletedAt = m.now()
	if state != "PENDING" {
		m.recordProviderCommand(
			command,
			state,
			claimedAt,
			m.now().Sub(claimedAt),
		)
	}
	if executeErr != nil &&
		(state == "FAILED" || state == "SENT" || state == "RECONCILED") {
		return result, nil
	}
	return result, executeErr
}

func (m *Module) failIllegalCommandResult(
	ctx context.Context,
	command ProviderCommand,
	claimedAt time.Time,
	err error,
) error {
	tag, failErr := m.database.Exec(ctx, `
		UPDATE human_calling_provider_commands
		SET state = 'FAILED', last_error_code = $2, updated_at = $3
		WHERE id = $1 AND state = 'SENDING'
	`, command.ID, illegalCallTransitionCode, m.now())
	if failErr != nil {
		return errors.Join(err, fmt.Errorf("fail illegal provider command result: %w", failErr))
	}
	if tag.RowsAffected() == 1 {
		m.recordProviderCommand(command, "FAILED", claimedAt, m.now().Sub(claimedAt))
	}
	return err
}

func hangupTargetAlreadyGone(command ProviderCommand, executeErr error) bool {
	return command.Action == CommandHangupLeg &&
		errors.Is(executeErr, ErrProviderTargetAbsent)
}

func (m *Module) providerCommandResult(
	command ProviderCommand,
	executeErr error,
) (string, string) {
	if executeErr == nil {
		return "SENT", ""
	}
	errorCode := safeProviderErrorCode(executeErr)
	if hangupTargetAlreadyGone(command, executeErr) {
		return "SENT", ""
	}
	if errors.Is(executeErr, ErrDefinitiveProviderFailure) ||
		errors.Is(executeErr, ErrProviderTargetAbsent) {
		return "FAILED", errorCode
	}
	if isCredentialCommand(command.Action) &&
		!command.createdAt.After(m.now().Add(-credentialRetryLifetime)) {
		return "FAILED", credentialRetryExhaustedCode
	}
	if m.now().Sub(command.createdAt) < safeProviderRetryWindow {
		return "PENDING", errorCode
	}
	return "AMBIGUOUS", errorCode
}

func (m *Module) finishCallLegCommand(
	ctx context.Context,
	command ProviderCommand,
	result ProviderResult,
	executeErr error,
) error {
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin provider command result: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	state, errorCode := m.providerCommandResult(command, executeErr)
	if command.CallLegID != "" {
		if err := lockCallThenCallLegForCommandMutation(
			ctx, tx, command.CallLegID,
		); err != nil {
			return err
		}
	}
	if state == "PENDING" && isOutboundCallWork(command.Action) {
		var endRequested bool
		if err := tx.QueryRow(ctx, `
			SELECT call.direction = 'OUTBOUND' AND EXISTS (
				SELECT 1 FROM human_calling_timeline timeline
				WHERE timeline.call_id = call.id
					AND timeline.kind = 'call.hangup.requested'
			)
			FROM human_calling_calls call
			JOIN human_calling_call_legs leg ON leg.call_id = call.id
			WHERE leg.id = $1
		`, command.CallLegID).Scan(&endRequested); err != nil {
			return fmt.Errorf("read outbound End intent after provider work: %w", err)
		}
		if endRequested {
			state = "AMBIGUOUS"
		}
	}
	terminalAbsentStop := false
	terminalAbsentCallID := ""
	terminalAbsentPracticeID := ""
	if command.CallLegID != "" && command.Action == CommandStopRingWindow &&
		errors.Is(executeErr, ErrProviderTargetAbsent) {
		var terminalOutcome, role, legState string
		if err := tx.QueryRow(ctx, `
			SELECT call.id::text, call.practice_id::text,
				COALESCE(call.terminal_outcome, ''), leg.role, leg.state
			FROM human_calling_calls call
			JOIN human_calling_call_legs leg ON leg.call_id = call.id
			WHERE leg.id = $1
		`, command.CallLegID).Scan(
			&terminalAbsentCallID,
			&terminalAbsentPracticeID,
			&terminalOutcome,
			&role,
			&legState,
		); err != nil {
			return fmt.Errorf("read absent Stop ring-window target: %w", err)
		}
		terminalAbsentStop = terminalOutcome != "" && role == "CALLER" &&
			(legState == "ENDED" || legState == "FAILED")
		if terminalAbsentStop {
			state = "RECONCILED"
			errorCode = ""
		}
	}
	resultTag, err := tx.Exec(ctx, `
		UPDATE human_calling_provider_commands
		SET state = $2, last_error_code = NULLIF($3, ''),
			sent_at = CASE WHEN $2 = 'SENT' THEN COALESCE(sent_at, $4) ELSE sent_at END,
			next_attempt_at = CASE WHEN $2 = 'PENDING' THEN $4 + interval '5 seconds' ELSE next_attempt_at END,
			updated_at = $4
		WHERE id = $1 AND state = 'SENDING'
	`, command.ID, state, errorCode, m.now())
	if err != nil {
		return fmt.Errorf("record provider command result: %w", err)
	}
	if terminalAbsentStop && resultTag.RowsAffected() == 1 {
		if err := appendTimeline(
			ctx,
			tx,
			terminalAbsentCallID,
			terminalAbsentPracticeID,
			"ring_window.terminalized",
			"",
			"",
			command.ID,
			opaqueReference(command.CallLegID),
			"PROVIDER_TARGET_ABSENT",
			m.now(),
		); err != nil {
			return err
		}
	}
	if command.Action == CommandCreateCredential && executeErr == nil {
		if _, err := tx.Exec(ctx, `
			UPDATE human_calling_credentials
			SET provider_credential_id = $2, provider_sip_username = $3,
				state = 'ACTIVE', last_error_code = NULL, updated_at = $4
			WHERE user_subject = (
				SELECT user_subject FROM human_calling_provider_commands WHERE id = $1
			)
		`, command.ID, result.CredentialID, result.SIPUsername, m.now()); err != nil {
			return fmt.Errorf("activate Staff credential: %w", err)
		}
	}
	if command.Action == CommandDisableCredential && executeErr == nil {
		if _, err := tx.Exec(ctx, `
			UPDATE human_calling_credentials
			SET state = 'DISABLED', last_error_code = NULL, updated_at = $2
			WHERE user_subject = (
				SELECT user_subject FROM human_calling_provider_commands WHERE id = $1
			)
		`, command.ID, m.now()); err != nil {
			return fmt.Errorf("disable Staff credential: %w", err)
		}
	}
	if isCredentialCommand(command.Action) && state == "FAILED" {
		if _, err := tx.Exec(ctx, `
			UPDATE human_calling_credentials
			SET state = 'FAILED', last_error_code = $2, updated_at = $3
			WHERE user_subject = (
				SELECT user_subject FROM human_calling_provider_commands WHERE id = $1
			)
		`, command.ID, errorCode, m.now()); err != nil {
			return fmt.Errorf("quarantine failed Staff credential command: %w", err)
		}
	}
	if command.CallLegID != "" && executeErr == nil &&
		(command.Action == CommandDialStaff || command.Action == CommandDialOutboundStaff ||
			command.Action == CommandDialOutboundDestination ||
			command.Action == CommandTransferStaff) {
		if command.Action == CommandTransferStaff {
			if _, err := tx.Exec(ctx, `
				UPDATE human_calling_call_legs
				SET state = CASE WHEN state = 'PENDING' THEN 'DIALING' ELSE state END,
					updated_at = $2
				WHERE id = $1
			`, command.CallLegID, m.now()); err != nil {
				return fmt.Errorf("record accepted Staff transfer: %w", err)
			}
		} else {
			if _, err := tx.Exec(ctx, `
			UPDATE human_calling_call_legs
			SET state = CASE WHEN state = 'PENDING' THEN 'DIALING' ELSE state END,
				provider_call_control_id = COALESCE(provider_call_control_id, NULLIF($2, '')),
				provider_call_leg_id = COALESCE(provider_call_leg_id, NULLIF($3, '')),
				updated_at = $4
			WHERE id = $1
		`, command.CallLegID, result.CallControlID, result.CallLegID, m.now()); err != nil {
				return fmt.Errorf("record accepted Staff Dial: %w", err)
			}
			var callID, subject, legState, terminal string
			var role callLegRole
			if err := tx.QueryRow(ctx, `
			SELECT leg.call_id::text, leg.role, COALESCE(leg.staff_subject, ''),
				leg.state,
				COALESCE(call.terminal_outcome, '')
			FROM human_calling_call_legs leg
			JOIN human_calling_calls call ON call.id = leg.call_id
			WHERE leg.id = $1
			FOR UPDATE OF call, leg
		`, command.CallLegID).Scan(
				&callID, &role, &subject, &legState, &terminal,
			); err != nil {
				return fmt.Errorf("read accepted Dial Call: %w", err)
			}
			if (terminal != "" || legState == "ENDING") && result.CallControlID != "" {
				if _, err := m.insertCallLegCommand(
					ctx, tx, callID, command.CallLegID, "", subject, CommandHangupLeg,
					result.CallControlID,
					map[string]any{"client_state": encodeCallLegClientState(
						callID, command.CallLegID, role, kindLateDialCleanup,
					)},
					"",
				); err != nil {
					return err
				}
			}
		}
	}
	if command.CallLegID != "" && state == "FAILED" {
		switch command.Action {
		case CommandDialStaff, CommandDialOutboundStaff, CommandDialOutboundDestination:
			if _, err := tx.Exec(ctx, `
				UPDATE human_calling_provider_commands
				SET state = 'RECONCILED', last_error_code = NULLIF($2, ''), updated_at = $3
				WHERE call_leg_id = $1 AND action = 'HANGUP_LEG'
					AND target_id IS NULL AND state = 'PENDING'
			`, command.CallLegID, errorCode, m.now()); err != nil {
				return fmt.Errorf("reconcile deferred Hangup without provider target: %w", err)
			}
			if err := m.failDialCallLeg(
				ctx, tx, command.CallLegID, command.Action, errorCode,
			); err != nil {
				return err
			}
		case CommandBridge:
			if err := m.failBridgeCallLeg(
				ctx, tx, command.CallLegID, errorCode,
			); err != nil {
				return err
			}
		case CommandTransferStaff:
			var transferID string
			if err := tx.QueryRow(ctx, `
				SELECT id::text FROM human_calling_staff_transfers
				WHERE provider_command_id = $1
			`, command.ID).Scan(&transferID); err != nil {
				return fmt.Errorf("read rejected staff transfer: %w", err)
			}
			if err := m.failStaffTransferTx(
				ctx, tx, transferID, StaffTransferFailed, errorCode,
				restoreTransferTargetAvailability,
			); err != nil {
				return err
			}
		case CommandAnswerCaller,
			CommandSpeakVoicemail, CommandStartVoicemailRecording:
			var callID string
			if err := tx.QueryRow(ctx, `SELECT call_id::text FROM human_calling_call_legs WHERE id = $1`,
				command.CallLegID).Scan(&callID); err != nil {
				return err
			}
			if err := m.failRoutingCall(ctx, tx, callID, errorCode); err != nil {
				return err
			}
		}
	}
	if command.CallLegID != "" &&
		(command.Action == CommandStartRingWindow || command.Action == CommandStopRingWindow) &&
		(state == "FAILED" || state == "AMBIGUOUS") {
		if err := m.recordDegradedCallerAudio(
			ctx, tx, command.ID, command.CallLegID, errorCode,
		); err != nil {
			return err
		}
	}
	if command.CallLegID != "" && command.Action == CommandHangupLeg && state == "SENT" &&
		errors.Is(executeErr, ErrProviderTargetAbsent) {
		if _, err := tx.Exec(ctx, `
			UPDATE human_calling_call_legs
			SET state = 'ENDED', ending_at = COALESCE(ending_at, $2),
				ended_at = COALESCE(ended_at, $2), updated_at = $2
			WHERE id = $1 AND state NOT IN ('ENDED', 'FAILED')
		`, command.CallLegID, m.now()); err != nil {
			return fmt.Errorf("converge absent Hangup target: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func lockCallThenCallLegForCommandMutation(
	ctx context.Context,
	tx pgx.Tx,
	callLegID string,
) error {
	var callID string
	if err := tx.QueryRow(ctx, `
		SELECT call_id::text
		FROM human_calling_call_legs
		WHERE id = $1
	`, callLegID).Scan(&callID); err != nil {
		return fmt.Errorf("read provider command Call ownership: %w", err)
	}
	var lockedCallID string
	if err := tx.QueryRow(ctx, `
		SELECT id::text
		FROM human_calling_calls
		WHERE id = $1
		FOR UPDATE
	`, callID).Scan(&lockedCallID); err != nil {
		return fmt.Errorf("lock provider command Call: %w", err)
	}
	var lockedCallLegID string
	if err := tx.QueryRow(ctx, `
		SELECT id::text
		FROM human_calling_call_legs
		WHERE id = $1 AND call_id = $2
		FOR UPDATE
	`, callLegID, lockedCallID).Scan(&lockedCallLegID); err != nil {
		return fmt.Errorf("lock provider command CallLeg: %w", err)
	}
	return nil
}

func isCredentialCommand(action CommandAction) bool {
	return action == CommandCreateCredential || action == CommandDisableCredential
}

func isOutboundCallWork(action CommandAction) bool {
	return action == CommandDialOutboundStaff ||
		action == CommandDialOutboundDestination || action == CommandBridge ||
		action == CommandTransferStaff
}

func (m *Module) failDialCallLeg(
	ctx context.Context,
	tx pgx.Tx,
	callLegID string,
	action CommandAction,
	errorCode string,
) error {
	if _, err := tx.Exec(ctx, `
		UPDATE human_calling_call_legs
		SET state = 'FAILED', ended_at = $2, error_code = $3, updated_at = $2
		WHERE id = $1 AND state NOT IN ('ENDED', 'FAILED')
	`, callLegID, m.now(), errorCode); err != nil {
		return fmt.Errorf("fail rejected Dial CallLeg: %w", err)
	}
	if action == CommandDialStaff || action == CommandDialOutboundStaff {
		if _, err := tx.Exec(ctx, `
			UPDATE human_calling_softphone_leases lease
			SET desired_available = false, session_healthy = false,
				version = version + 1, updated_at = $2
			FROM human_calling_call_legs leg
			WHERE leg.id = $1 AND lease.user_subject = leg.staff_subject
		`, callLegID, m.now()); err != nil {
			return fmt.Errorf("degrade failed Staff Dial readiness: %w", err)
		}
	}
	if action == CommandDialStaff {
		return nil
	}
	var callID string
	if err := tx.QueryRow(ctx, `
		SELECT call_id::text FROM human_calling_call_legs WHERE id = $1
	`, callLegID).Scan(&callID); err != nil {
		return fmt.Errorf("read rejected outbound Dial Call: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE human_calling_calls
		SET terminal_outcome = 'UNANSWERED', ended_at = COALESCE(ended_at, $2),
			updated_at = $2
		WHERE id = $1 AND terminal_outcome IS NULL
	`, callID, m.now()); err != nil {
		return fmt.Errorf("end rejected outbound Dial: %w", err)
	}
	return m.endRemainingCallLegs(ctx, tx, callID)
}

func (m *Module) failBridgeCallLeg(
	ctx context.Context,
	tx pgx.Tx,
	callLegID string,
	errorCode string,
) error {
	if _, err := tx.Exec(ctx, `
		UPDATE human_calling_call_legs
		SET state = 'ENDING', ending_at = COALESCE(
				ending_at,
				GREATEST($2, COALESCE(answered_at, $2))
			),
			error_code = $3, updated_at = $2
		WHERE id = $1 AND state = 'BRIDGE_PENDING'
	`, callLegID, m.now(), errorCode); err != nil {
		return fmt.Errorf("release rejected Bridge: %w", err)
	}
	var callID, subject, controlID string
	var role callLegRole
	var direction CallDirection
	if err := tx.QueryRow(ctx, `
		SELECT leg.call_id::text, leg.role, COALESCE(leg.staff_subject, ''),
			leg.provider_call_control_id, call.direction
		FROM human_calling_call_legs leg
		JOIN human_calling_calls call ON call.id = leg.call_id
		WHERE leg.id = $1
	`, callLegID).Scan(&callID, &role, &subject, &controlID, &direction); err != nil {
		return fmt.Errorf("read rejected Bridge CallLeg: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE human_calling_call_recordings SET
			audio_state = 'UNAVAILABLE', last_error_code = COALESCE(NULLIF($2, ''), 'BRIDGE_FAILED'),
			updated_at = $3
		WHERE call_id = $1 AND audio_state = 'PROCESSING'
	`, callID, errorCode, m.now()); err != nil {
		return fmt.Errorf("fail rejected Bridge recording: %w", err)
	}
	if _, err := m.insertCallLegCommand(
		ctx, tx, callID, callLegID, "", subject, CommandHangupLeg, controlID,
		map[string]any{"client_state": encodeCallLegClientState(
			callID, callLegID, role, kindCleanup,
		)},
		"",
	); err != nil {
		return err
	}
	if direction == CallOutbound {
		return m.failRoutingCall(ctx, tx, callID, errorCode)
	}
	return m.maybeStartVoicemailAfterRingCompleted(ctx, tx, callID)
}

func (m *Module) insertCallLegCommand(
	ctx context.Context,
	tx pgx.Tx,
	callID string,
	callLegID string,
	peerCallLegID string,
	userSubject string,
	action CommandAction,
	targetID string,
	payload map[string]any,
	dependencyID string,
) (string, error) {
	if action == CommandHangupLeg {
		var existingID string
		err := tx.QueryRow(ctx, `
			SELECT id::text FROM human_calling_provider_commands
			WHERE call_leg_id = $1 AND action = 'HANGUP_LEG'
				AND target_id = $2
				AND state IN ('PENDING', 'SENDING', 'SENT', 'AMBIGUOUS', 'RECONCILED')
			ORDER BY created_at, id
			LIMIT 1
		`, callLegID, targetID).Scan(&existingID)
		if err == nil {
			return existingID, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("read existing Hangup command: %w", err)
		}
		if targetID != "" {
			err = tx.QueryRow(ctx, `
				UPDATE human_calling_provider_commands
				SET target_id = $2, depends_on_command_id = NULL, updated_at = $3
				WHERE id = (
					SELECT id FROM human_calling_provider_commands
					WHERE call_leg_id = $1 AND action = 'HANGUP_LEG'
						AND target_id IS NULL AND state = 'PENDING'
					ORDER BY created_at, id
					LIMIT 1
					FOR UPDATE
				)
				RETURNING id::text
			`, callLegID, targetID, m.now()).Scan(&existingID)
			if err == nil {
				return existingID, nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return "", fmt.Errorf("bind deferred Hangup target: %w", err)
			}
		}
	}
	commandID := uuid.NewString()
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode %s command: %w", action, err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO human_calling_provider_commands (
			id, call_id, call_leg_id, peer_call_leg_id, user_subject,
			action, target_id, payload, depends_on_command_id, next_attempt_at
		)
		VALUES (
			$1, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid,
			NULLIF($4, '')::uuid, NULLIF($5, ''), $6, NULLIF($7, ''),
			$8, NULLIF($9, '')::uuid, $10
		)
	`, commandID, callID, callLegID, peerCallLegID, userSubject, action,
		targetID, encoded, dependencyID, m.now()); err != nil {
		return "", fmt.Errorf("commit %s command: %w", action, err)
	}
	return commandID, nil
}
