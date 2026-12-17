package messaging_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/humancalling"
	"github.com/chasef07/acuity_product/backend/internal/messaging"
	"github.com/chasef07/acuity_product/backend/internal/testaccess"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
	"github.com/chasef07/acuity_product/backend/internal/work"
	"github.com/chasef07/acuity_product/backend/internal/workspace"
	"github.com/jackc/pgx/v5/pgxpool"
)

const automaticTaskAcknowledgementCopy = "We received your request and shared it with our office team. Someone will follow up with you soon. Reply STOP to opt out."

type automaticAcknowledgementTestFixture struct {
	db         *testdb.DB
	pool       *pgxpool.Pool
	module     *messaging.Module
	worker     *messaging.Module
	ingress    *messaging.Module
	provider   *providerFixture
	task       work.Task
	work       *work.Module
	practiceID string
	locationID string
	identity   access.Identity
	now        time.Time
	clock      *time.Time
	privateKey ed25519.PrivateKey
}

func newAutomaticAcknowledgementTestFixture(
	t *testing.T,
	configuration bool,
) automaticAcknowledgementTestFixture {
	t.Helper()
	db := testdb.Open(t)
	pool := db.Owner
	now := time.Date(2026, time.August, 20, 10, 0, 0, 0, time.UTC)
	clock := &now
	accessModule := access.New(db.As(testdb.Portal), func() time.Time { return *clock })
	_, err := access.New(pool, func() time.Time { return *clock }).Provision(context.Background(), access.Provisioning{
		Environment: "test",
		RequestedBy: "automatic-task-acknowledgement-scenarios",
		Practices: []access.PracticeProvision{{
			Key:  "automatic-acknowledgement-scenarios",
			Name: "Automatic Acknowledgement Scenarios",
			Locations: []access.LocationProvision{{
				Key:             "main",
				Name:            "Main",
				AbitaOfficeKeys: []string{"automatic-acknowledgement-scenarios-office"},
			}},
			AccessGrants: []access.AccessGrantProvision{{
				Key:           "staff",
				Email:         "staff@automatic-acknowledgement.test",
				Role:          access.RoleStaff,
				LocationScope: access.LocationScopeAll,
			}},
		}},
	})
	if err != nil {
		t.Fatalf("provision automatic acknowledgement scenario: %v", err)
	}
	identity := access.Identity{
		Subject:       "automatic-acknowledgement-staff",
		Email:         "staff@automatic-acknowledgement.test",
		EmailVerified: true,
	}
	testaccess.Activate(t, accessModule, identity)
	var practiceID, locationID string
	if err := pool.QueryRow(context.Background(), `
		SELECT practice.id::text, location.id::text
		FROM access_practices practice
		JOIN access_locations location ON location.practice_id = practice.id
		WHERE practice.provisioning_key = 'automatic-acknowledgement-scenarios'
			AND location.provisioning_key = 'main'
	`).Scan(&practiceID, &locationID); err != nil {
		t.Fatalf("read automatic acknowledgement scenario scope: %v", err)
	}
	workModule := work.New(db.As(testdb.Portal), accessModule, func() time.Time { return *clock })
	provider := &providerFixture{}
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("create automatic acknowledgement webhook key: %v", err)
	}
	moduleConfig := messaging.Config{
		WebhookPublicKeys: [][]byte{publicKey},
	}
	module := messaging.New(
		db.As(testdb.Portal),
		accessModule,
		workModule,
		provider,
		moduleConfig,
		func() time.Time { return *clock },
	)
	worker := messaging.New(
		db.As(testdb.Worker),
		accessModule,
		workModule,
		provider,
		moduleConfig,
		func() time.Time { return *clock },
	)
	ingress := messaging.New(
		db.As(testdb.Provider),
		accessModule,
		workModule,
		provider,
		moduleConfig,
		func() time.Time { return *clock },
	)
	if configuration {
		if err := messaging.New(
			pool,
			accessModule,
			workModule,
			provider,
			moduleConfig,
			func() time.Time { return *clock },
		).Provision(context.Background(), []messaging.LocationProvision{{
			PracticeKey:        "automatic-acknowledgement-scenarios",
			LocationKey:        "main",
			Sender:             "+17275550100",
			MessagingProfileID: "automatic-acknowledgement-profile",
		}}); err != nil {
			t.Fatalf("provision automatic acknowledgement Messaging: %v", err)
		}
	}
	task, status, err := workModule.CreateAITask(
		context.Background(),
		work.CreateAITaskCommand{
			Service: access.ServiceIdentity{
				Subject:       "abita-automatic-acknowledgement",
				PracticeID:    practiceID,
				LocationScope: access.LocationScopeAll,
				Capabilities:  []access.ServiceCapability{access.ServiceCapabilityCreateTask},
			},
			OfficeKey:      "automatic-acknowledgement-scenarios-office",
			OfficePhone:    "+17275919997",
			SourceCallID:   "automatic-acknowledgement-scenario-call",
			IdempotencyKey: "automatic-acknowledgement-scenario-task",
			Phone:          "+17275550199",
			Summary:        "Caller needs office follow-up",
			Message:        "Caller asked the office to return the call.",
			Category:       work.TaskCategoryOther,
			Urgency:        work.TaskUrgencyNormal,
		},
	)
	if err != nil || status != work.TaskCreated {
		t.Fatalf("create automatic acknowledgement scenario Task = %#v, %q, %v", task, status, err)
	}
	return automaticAcknowledgementTestFixture{
		db: db, pool: pool, module: module, worker: worker, ingress: ingress, provider: provider, task: task, work: workModule,
		practiceID: practiceID, locationID: locationID, identity: identity, now: now,
		clock:      clock,
		privateKey: privateKey,
	}
}

func TestQueueTaskAcknowledgementPreservesPreSendNonDeliveryEvidence(t *testing.T) {
	tests := []struct {
		name             string
		configuration    bool
		prepare          func(*testing.T, automaticAcknowledgementTestFixture)
		ackState         string
		ackFailure       string
		messageCount     int
		messageDelivery  string
		messageFailure   string
		providerCommands int
	}{
		{
			name: "resolved before queue", configuration: true,
			prepare: func(t *testing.T, fixture automaticAcknowledgementTestFixture) {
				_, err := fixture.pool.Exec(context.Background(), `
					UPDATE work_tasks
					SET state = 'COMPLETED', completed_by_kind = 'SERVICE',
						completed_by_subject = 'test-resolution', completed_at = $2,
						close_reason = 'DONE', version = version + 1, updated_at = $2
					WHERE id = $1
				`, fixture.task.ID, fixture.now)
				if err != nil {
					t.Fatalf("resolve Task before acknowledgement queue: %v", err)
				}
			},
			ackState: "NOT_NEEDED", ackFailure: "TASK_ALREADY_RESOLVED",
		},
		{
			name: "missing configuration", configuration: false,
			ackState: "PENDING", ackFailure: "SENDER_CONFIGURATION_UNAVAILABLE",
		},
		{
			name: "inactive configuration", configuration: true,
			prepare: func(t *testing.T, fixture automaticAcknowledgementTestFixture) {
				_, err := fixture.pool.Exec(context.Background(), `
					UPDATE messaging_location_configurations SET active = false
					WHERE practice_id = $1 AND location_id = $2
				`, fixture.practiceID, fixture.locationID)
				if err != nil {
					t.Fatalf("deactivate Messaging configuration: %v", err)
				}
			},
			ackState: "PENDING", ackFailure: "SENDER_CONFIGURATION_INACTIVE",
		},
		{
			name: "caller opted out", configuration: true,
			prepare: func(t *testing.T, fixture automaticAcknowledgementTestFixture) {
				_, err := fixture.pool.Exec(context.Background(), `
					INSERT INTO messaging_threads (
						practice_id, location_id, office_phone, external_phone,
						outbound_blocked, opt_out_evidence_at, opt_out_evidence_event_id,
						created_at, updated_at
					) VALUES ($1, $2, '+17275550100', $3, true, $4, 'opt-out-event', $4, $4)
				`, fixture.practiceID, fixture.locationID, fixture.task.Phone, fixture.now)
				if err != nil {
					t.Fatalf("record caller opt-out evidence: %v", err)
				}
			},
			ackState: "MESSAGE_QUEUED", messageCount: 1,
			messageDelivery: "FAILED", messageFailure: "OUTBOUND_BLOCKED",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newAutomaticAcknowledgementTestFixture(t, test.configuration)
			if test.prepare != nil {
				test.prepare(t, fixture)
			}
			processed, err := fixture.worker.QueueNextTaskAcknowledgement(context.Background())
			if err != nil || !processed {
				t.Fatalf("queue automatic acknowledgement = %t, %v", processed, err)
			}
			var ackState, ackFailure string
			if err := fixture.pool.QueryRow(context.Background(), `
				SELECT state, COALESCE(safe_failure_code, '')
				FROM work_task_acknowledgements WHERE task_id = $1
			`, fixture.task.ID).Scan(&ackState, &ackFailure); err != nil {
				t.Fatalf("read acknowledgement outcome: %v", err)
			}
			var messageCount, providerCommands int
			var messageDelivery, messageFailure string
			if err := fixture.pool.QueryRow(context.Background(), `
				SELECT
					count(*),
					COALESCE(min(delivery_state), ''),
					COALESCE(min(safe_failure_code), '')
				FROM messaging_messages WHERE task_id = $1
			`, fixture.task.ID).Scan(&messageCount, &messageDelivery, &messageFailure); err != nil {
				t.Fatalf("read automatic Message outcome: %v", err)
			}
			if err := fixture.pool.QueryRow(context.Background(), `
				SELECT count(*) FROM messaging_provider_commands command
				JOIN messaging_messages message ON message.id = command.message_id
				WHERE message.task_id = $1
			`, fixture.task.ID).Scan(&providerCommands); err != nil {
				t.Fatalf("count automatic provider commands: %v", err)
			}
			if ackState != test.ackState || ackFailure != test.ackFailure ||
				messageCount != test.messageCount || messageDelivery != test.messageDelivery ||
				messageFailure != test.messageFailure || providerCommands != test.providerCommands ||
				len(fixture.provider.commands) != 0 {
				t.Fatalf(
					"pre-send evidence = ack (%q, %q), Message (%d, %q, %q), commands %d, provider %#v",
					ackState, ackFailure, messageCount, messageDelivery, messageFailure,
					providerCommands, fixture.provider.commands,
				)
			}
		})
	}
}

func TestQueueTaskAcknowledgementConvergesAcrossConcurrentClaimsAndTransactionInterruption(t *testing.T) {
	t.Run("concurrent claims", func(t *testing.T) {
		fixture := newAutomaticAcknowledgementTestFixture(t, true)
		results := make(chan bool, 8)
		errors := make(chan error, 8)
		for range 8 {
			go func() {
				processed, err := fixture.worker.QueueNextTaskAcknowledgement(context.Background())
				results <- processed
				errors <- err
			}()
		}
		processedCount := 0
		for range 8 {
			if err := <-errors; err != nil {
				t.Fatalf("concurrent automatic acknowledgement claim: %v", err)
			}
			if <-results {
				processedCount++
			}
		}
		var messages, commands int
		if err := fixture.pool.QueryRow(context.Background(), `
			SELECT
				(SELECT count(*) FROM messaging_messages WHERE task_id = $1),
				(SELECT count(*) FROM messaging_provider_commands command
					JOIN messaging_messages message ON message.id = command.message_id
					WHERE message.task_id = $1)
		`, fixture.task.ID).Scan(&messages, &commands); err != nil {
			t.Fatalf("count concurrent acknowledgement effects: %v", err)
		}
		if processedCount != 1 || messages != 1 || commands != 1 {
			t.Fatalf("concurrent claims = %d processed, %d Messages, %d commands", processedCount, messages, commands)
		}
	})

	t.Run("rollback between Message and intent completion", func(t *testing.T) {
		fixture := newAutomaticAcknowledgementTestFixture(t, true)
		if _, err := fixture.pool.Exec(context.Background(), `
			CREATE FUNCTION reject_acknowledgement_completion() RETURNS trigger
			LANGUAGE plpgsql AS $$ BEGIN
				IF NEW.state = 'MESSAGE_QUEUED' THEN
					RAISE EXCEPTION 'simulated acknowledgement completion interruption';
				END IF;
				RETURN NEW;
			END $$;
			CREATE TRIGGER reject_acknowledgement_completion
			BEFORE UPDATE ON work_task_acknowledgements
			FOR EACH ROW EXECUTE FUNCTION reject_acknowledgement_completion();
		`); err != nil {
			t.Fatalf("install acknowledgement interruption: %v", err)
		}
		if processed, err := fixture.worker.QueueNextTaskAcknowledgement(context.Background()); err == nil || processed {
			t.Fatalf("interrupted acknowledgement queue = %t, %v; want rollback", processed, err)
		}
		var state string
		var messages, commands int
		if err := fixture.pool.QueryRow(context.Background(), `
			SELECT
				(SELECT state FROM work_task_acknowledgements WHERE task_id = $1),
				(SELECT count(*) FROM messaging_messages WHERE task_id = $1),
				(SELECT count(*) FROM messaging_provider_commands command
					JOIN messaging_messages message ON message.id = command.message_id
					WHERE message.task_id = $1)
		`, fixture.task.ID).Scan(&state, &messages, &commands); err != nil {
			t.Fatalf("read rolled-back acknowledgement: %v", err)
		}
		if state != "PENDING" || messages != 0 || commands != 0 {
			t.Fatalf("rolled-back acknowledgement = %q, %d Messages, %d commands", state, messages, commands)
		}
		if _, err := fixture.pool.Exec(context.Background(), `
			DROP TRIGGER reject_acknowledgement_completion ON work_task_acknowledgements;
			DROP FUNCTION reject_acknowledgement_completion();
		`); err != nil {
			t.Fatalf("remove acknowledgement interruption: %v", err)
		}
		processed, err := fixture.worker.QueueNextTaskAcknowledgement(context.Background())
		if err != nil || !processed {
			t.Fatalf("retry interrupted acknowledgement = %t, %v", processed, err)
		}
		if err := fixture.pool.QueryRow(context.Background(), `
			SELECT
				(SELECT count(*) FROM messaging_messages WHERE task_id = $1),
				(SELECT count(*) FROM messaging_provider_commands command
					JOIN messaging_messages message ON message.id = command.message_id
					WHERE message.task_id = $1)
		`, fixture.task.ID).Scan(&messages, &commands); err != nil {
			t.Fatalf("read retried acknowledgement: %v", err)
		}
		if messages != 1 || commands != 1 {
			t.Fatalf("retried acknowledgement = %d Messages, %d commands", messages, commands)
		}
	})
}

func TestStaffSendAndAutomaticTaskAcknowledgementUseOneLockOrder(t *testing.T) {
	fixture := newAutomaticAcknowledgementTestFixture(t, true)
	ctx := context.Background()
	if _, err := fixture.pool.Exec(ctx, `
		INSERT INTO messaging_threads (
			practice_id, location_id, office_phone, external_phone,
			created_at, updated_at
		) VALUES ($1, $2, '+17275550100', $3, $4, $4)
	`, fixture.practiceID, fixture.locationID, fixture.task.Phone, fixture.now); err != nil {
		t.Fatalf("seed shared Message Thread: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `
		CREATE FUNCTION pause_staff_thread_update() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			IF current_setting('application_name') = 'automatic-ack-staff-send' THEN
				PERFORM pg_advisory_lock(39001);
			END IF;
			RETURN NEW;
		END $$;
		CREATE TRIGGER pause_staff_thread_update
		AFTER UPDATE ON messaging_threads
		FOR EACH ROW EXECUTE FUNCTION pause_staff_thread_update();
	`); err != nil {
		t.Fatalf("install staff Message Thread barrier: %v", err)
	}

	barrierConnection, err := fixture.pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire staff Message Thread barrier: %v", err)
	}
	t.Cleanup(barrierConnection.Release)
	if _, err := barrierConnection.Exec(ctx, `SELECT pg_advisory_lock(39001)`); err != nil {
		t.Fatalf("hold staff Message Thread barrier: %v", err)
	}

	staffPool := openMessagingTestPoolWithApplicationName(t, fixture.db.As(testdb.Portal), "automatic-ack-staff-send")
	staffAccess := access.New(staffPool, func() time.Time { return *fixture.clock })
	staffModule := messaging.New(
		staffPool,
		staffAccess,
		work.New(staffPool, staffAccess, func() time.Time { return *fixture.clock }),
		fixture.provider,
		messaging.Config{},
		func() time.Time { return *fixture.clock },
	)
	queuePool := openMessagingTestPoolWithApplicationName(t, fixture.db.As(testdb.Worker), "automatic-ack-queue")
	queueAccess := access.New(queuePool, func() time.Time { return *fixture.clock })
	queueModule := messaging.New(
		queuePool,
		queueAccess,
		work.New(queuePool, queueAccess, func() time.Time { return *fixture.clock }),
		fixture.provider,
		messaging.Config{},
		func() time.Time { return *fixture.clock },
	)

	staffResult := make(chan error, 1)
	go func() {
		_, _, err := staffModule.Send(ctx, messaging.SendCommand{
			Identity:       fixture.identity,
			PracticeID:     fixture.practiceID,
			LocationID:     fixture.locationID,
			TaskID:         fixture.task.ID,
			Destination:    fixture.task.Phone,
			Body:           "Staff is following up now.",
			IdempotencyKey: "staff-send-during-automatic-acknowledgement",
		})
		staffResult <- err
	}()
	staffPID := waitForMessagingPostgresWaiter(t, fixture.pool, "automatic-ack-staff-send", 0)

	queueResult := make(chan error, 1)
	go func() {
		queued, err := queueModule.QueueNextTaskAcknowledgement(ctx)
		if err == nil && !queued {
			err = errors.New("automatic Task acknowledgement was not queued")
		}
		queueResult <- err
	}()
	waitForMessagingPostgresWaiter(t, fixture.pool, "automatic-ack-queue", staffPID)
	if _, err := barrierConnection.Exec(ctx, `SELECT pg_advisory_unlock(39001)`); err != nil {
		t.Fatalf("release staff Message Thread barrier: %v", err)
	}

	for name, result := range map[string]<-chan error{
		"staff Send":                staffResult,
		"automatic acknowledgement": queueResult,
	} {
		select {
		case err := <-result:
			if err != nil {
				t.Errorf("%s failed under mixed concurrency: %v", name, err)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("%s did not finish under mixed concurrency", name)
		}
	}
}

func openMessagingTestPoolWithApplicationName(t *testing.T, role *pgxpool.Pool, name string) *pgxpool.Pool {
	t.Helper()
	config := role.Config()
	config.ConnConfig.RuntimeParams["application_name"] = name
	config.MaxConns = 2
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatalf("open named Messaging test pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func waitForMessagingPostgresWaiter(
	t *testing.T,
	pool *pgxpool.Pool,
	applicationName string,
	blockerPID int32,
) int32 {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var pid int32
		err := pool.QueryRow(context.Background(), `
			SELECT pid
			FROM pg_stat_activity
			WHERE datname = current_database()
				AND application_name = $1
				AND wait_event_type = 'Lock'
				AND ($2::integer = 0 OR $2 = ANY(pg_blocking_pids(pid)))
			ORDER BY pid
			LIMIT 1
		`, applicationName, blockerPID).Scan(&pid)
		if err == nil {
			return pid
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("inspect PostgreSQL waiter %q: %v", applicationName, err)
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("PostgreSQL did not expose waiter %q blocked by PID %d", applicationName, blockerPID)
	return 0
}

func TestAutomaticTaskAcknowledgementProjectsProviderRejectionAndUnknownOutcome(t *testing.T) {
	tests := []struct {
		name      string
		sendError error
		delivery  string
		failure   string
	}{
		{name: "rejected", sendError: messaging.ErrRejected, delivery: "FAILED", failure: "PROVIDER_REJECTED"},
		{name: "unknown", sendError: errors.New("provider connection ended without a response"), delivery: "UNKNOWN", failure: "PROVIDER_OUTCOME_UNKNOWN"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newAutomaticAcknowledgementTestFixture(t, true)
			fixture.provider.sendError = test.sendError
			if queued, err := fixture.worker.QueueNextTaskAcknowledgement(context.Background()); err != nil || !queued {
				t.Fatalf("queue automatic acknowledgement = %t, %v", queued, err)
			}
			if processed, err := fixture.worker.ProcessNextCommand(context.Background()); err != nil || !processed {
				t.Fatalf("process automatic acknowledgement = %t, %v", processed, err)
			}
			var delivery, failure string
			if err := fixture.pool.QueryRow(context.Background(), `
				SELECT delivery_state, COALESCE(safe_failure_code, '')
				FROM messaging_messages WHERE task_id = $1
			`, fixture.task.ID).Scan(&delivery, &failure); err != nil {
				t.Fatalf("read provider acknowledgement outcome: %v", err)
			}
			if delivery != test.delivery || failure != test.failure || len(fixture.provider.commands) != 1 ||
				fixture.provider.commands[0].Body != automaticTaskAcknowledgementCopy {
				t.Fatalf("provider acknowledgement outcome = (%q, %q), commands %#v", delivery, failure, fixture.provider.commands)
			}
		})
	}
}

func TestAutomaticTaskAcknowledgementProjectsDuplicateProviderFailureReceiptOnce(t *testing.T) {
	fixture := newAutomaticAcknowledgementTestFixture(t, true)
	if queued, err := fixture.worker.QueueNextTaskAcknowledgement(context.Background()); err != nil || !queued {
		t.Fatalf("queue automatic acknowledgement = %t, %v", queued, err)
	}
	if processed, err := fixture.worker.ProcessNextCommand(context.Background()); err != nil || !processed {
		t.Fatalf("send automatic acknowledgement = %t, %v", processed, err)
	}
	providerCommand := fixture.provider.commands[0]
	rawReceipt := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.finalized","id":"automatic-acknowledgement-failed","occurred_at":"%s","payload":{"id":"provider-message-1","from":{"phone_number":"+17275550100"},"to":[{"phone_number":"%s","status":"delivery_failed"}],"errors":[{"code":"40001"}]}}}`,
		fixture.now.Format(time.RFC3339),
		fixture.task.Phone,
	))
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	signature := base64.StdEncoding.EncodeToString(ed25519.Sign(
		fixture.privateKey,
		append([]byte(timestamp+"|"), rawReceipt...),
	))
	first, err := fixture.ingress.ReceiveWebhook(
		context.Background(), providerCommand.CallbackToken, rawReceipt, timestamp, signature,
	)
	if err != nil {
		t.Fatalf("receive automatic acknowledgement failure: %v", err)
	}
	duplicate, err := fixture.ingress.ReceiveWebhook(
		context.Background(), providerCommand.CallbackToken, rawReceipt, timestamp, signature,
	)
	if err != nil || first.Duplicate || !duplicate.Duplicate {
		t.Fatalf("automatic acknowledgement receipts = %#v, %#v, %v", first, duplicate, err)
	}
	if processed, err := fixture.worker.ProcessNextReceipt(context.Background()); err != nil || !processed {
		t.Fatalf("project automatic acknowledgement failure = %t, %v", processed, err)
	}
	if processed, err := fixture.worker.ProcessNextReceipt(context.Background()); err != nil || processed {
		t.Fatalf("replay automatic acknowledgement failure = %t, %v; want idle", processed, err)
	}
	var delivery, failure string
	var version int
	if err := fixture.pool.QueryRow(context.Background(), `
		SELECT delivery_state, COALESCE(safe_failure_code, ''), version
		FROM messaging_messages WHERE task_id = $1
	`, fixture.task.ID).Scan(&delivery, &failure, &version); err != nil {
		t.Fatalf("read automatic acknowledgement delivery failure: %v", err)
	}
	if delivery != "FAILED" || failure == "" || version != 3 {
		t.Fatalf("automatic acknowledgement delivery failure = (%q, %q, version %d)", delivery, failure, version)
	}
}

func TestSendCommitsOneLocationScopedMessageBeforeProviderContact(t *testing.T) {
	db := testdb.Open(t)
	pool := db.Owner
	now := time.Date(2026, time.July, 29, 12, 0, 0, 0, time.UTC)
	accessModule := access.New(db.As(testdb.Portal), func() time.Time { return now })
	_, err := access.New(pool, func() time.Time { return now }).Provision(context.Background(), access.Provisioning{
		Environment: "test",
		RequestedBy: "messaging-send-test",
		Practices: []access.PracticeProvision{{
			Key:  "message-practice",
			Name: "Message Practice",
			Locations: []access.LocationProvision{{
				Key:             "message-office",
				Name:            "Message Office",
				AbitaOfficeKeys: []string{"message-office"},
			}, {
				Key:  "message-office-two",
				Name: "Message Office Two",
			}},
			AccessGrants: []access.AccessGrantProvision{{
				Key:           "message-staff",
				Email:         "staff@message.test",
				Role:          access.RoleStaff,
				LocationScope: access.LocationScopeAll,
			}},
		}},
	})
	if err != nil {
		t.Fatalf("provision Access fixture: %v", err)
	}
	identity := access.Identity{
		Subject:       "message-staff-subject",
		Email:         "staff@message.test",
		EmailVerified: true,
	}
	authorization := testaccess.Activate(t, accessModule, identity)
	provider := &providerFixture{}
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("create webhook key: %v", err)
	}
	workModule := work.New(db.As(testdb.Portal), accessModule, func() time.Time { return now })
	moduleConfig := messaging.Config{
		WebhookPublicKeys: [][]byte{publicKey},
	}
	module := messaging.New(
		db.As(testdb.Portal),
		accessModule,
		workModule,
		provider,
		moduleConfig,
		func() time.Time { return now },
	)
	moduleWorker := messaging.New(
		db.As(testdb.Worker),
		accessModule,
		workModule,
		provider,
		moduleConfig,
		func() time.Time { return now },
	)
	moduleProvider := messaging.New(
		db.As(testdb.Provider),
		accessModule,
		workModule,
		provider,
		moduleConfig,
		func() time.Time { return now },
	)
	reads := workspace.New(db.As(testdb.Portal), accessModule)
	if err := messaging.New(
		pool,
		accessModule,
		workModule,
		provider,
		moduleConfig,
		func() time.Time { return now },
	).Provision(context.Background(), []messaging.LocationProvision{{
		PracticeKey:        "message-practice",
		LocationKey:        "message-office",
		Sender:             "+17275550100",
		MessagingProfileID: "profile-message-office",
	}, {
		PracticeKey:        "message-practice",
		LocationKey:        "message-office-two",
		Sender:             "+17275550101",
		MessagingProfileID: "profile-message-office-two",
	}}); err != nil {
		t.Fatalf("provision Messaging fixture: %v", err)
	}
	if err := moduleWorker.RecoverInterruptedCommands(context.Background()); err != nil {
		t.Fatalf("recover empty interrupted-command set: %v", err)
	}
	var workspaceVersionBefore int
	if err := pool.QueryRow(
		context.Background(),
		`SELECT workspace_version FROM access_practices WHERE id = $1`,
		authorization.Practice.ID,
	).Scan(&workspaceVersionBefore); err != nil {
		t.Fatalf("read workspace version before send: %v", err)
	}
	if _, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		Destination:    "wrong +1 727 555 0199",
		Body:           "This must fail closed.",
		IdempotencyKey: "message-invalid-destination",
	}); !errors.Is(err, messaging.ErrInvalidInput) {
		t.Fatalf("malformed destination error = %v", err)
	}
	var rejectedMessages, rejectedCommands, workspaceVersionAfterReject int
	if err := pool.QueryRow(context.Background(), `
		SELECT
			(SELECT count(*) FROM messaging_messages),
			(SELECT count(*) FROM messaging_provider_commands),
			(SELECT workspace_version FROM access_practices WHERE id = $1)
	`, authorization.Practice.ID).Scan(
		&rejectedMessages,
		&rejectedCommands,
		&workspaceVersionAfterReject,
	); err != nil {
		t.Fatalf("inspect rejected destination: %v", err)
	}
	if rejectedMessages != 0 ||
		rejectedCommands != 0 ||
		workspaceVersionAfterReject != workspaceVersionBefore {
		t.Fatalf(
			"rejected destination changed state: messages=%d commands=%d version=%d",
			rejectedMessages,
			rejectedCommands,
			workspaceVersionAfterReject,
		)
	}

	first, firstStatus, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		Destination:    "(727) 555-0199",
		Body:           "Your records are ready.",
		IdempotencyKey: "message-send-1",
	})
	if err != nil {
		t.Fatalf("send Message: %v", err)
	}
	replayed, replayStatus, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		Destination:    "+17275550199",
		Body:           "Your records are ready.",
		IdempotencyKey: "message-send-1",
	})
	if err != nil {
		t.Fatalf("replay Message: %v", err)
	}

	if firstStatus != messaging.MessageCreated ||
		replayStatus != messaging.MessageDuplicate ||
		replayed.ID != first.ID {
		t.Fatalf(
			"send receipts = (%q, %q, %q), want created, duplicate, %q",
			firstStatus,
			replayStatus,
			replayed.ID,
			first.ID,
		)
	}
	if first.Direction != messaging.DirectionOutbound ||
		first.Delivery != messaging.DeliverySending ||
		first.Sender != "+17275550100" ||
		first.Destination != "+17275550199" ||
		first.Thread.ExternalPhone != "+17275550199" ||
		first.Thread.LocationID != authorization.Locations[0].ID {
		t.Fatalf("committed Message = %#v", first)
	}
	if len(provider.commands) != 0 {
		t.Fatalf("provider contacted during browser transaction: %#v", provider.commands)
	}

	var threads, messages, commands, workspaceVersion int
	if err := pool.QueryRow(context.Background(), `
		SELECT
			(SELECT count(*) FROM messaging_threads),
			(SELECT count(*) FROM messaging_messages),
			(SELECT count(*) FROM messaging_provider_commands),
			(SELECT workspace_version FROM access_practices WHERE id = $1)
	`, authorization.Practice.ID).Scan(
		&threads,
		&messages,
		&commands,
		&workspaceVersion,
	); err != nil {
		t.Fatalf("inspect durable send: %v", err)
	}
	if threads != 1 ||
		messages != 1 ||
		commands != 1 ||
		workspaceVersion != workspaceVersionBefore+1 {
		t.Fatalf(
			"durable send = %d Threads, %d Messages, %d commands, version %d",
			threads,
			messages,
			commands,
			workspaceVersion,
		)
	}
	processed, err := moduleWorker.ProcessNextCommand(context.Background())
	if err != nil || !processed {
		t.Fatalf("process Message provider command = %t, %v", processed, err)
	}
	if len(provider.commands) != 1 {
		t.Fatalf("provider command count = %d, want 1", len(provider.commands))
	}
	providerCommand := provider.commands[0]
	if providerCommand.MessageID != first.ID ||
		providerCommand.Sender != "+17275550100" ||
		providerCommand.Destination != "+17275550199" ||
		providerCommand.Body != "Your records are ready." ||
		providerCommand.MessagingProfileID != "profile-message-office" ||
		providerCommand.CallbackToken == "" {
		t.Fatalf("provider command = %#v", providerCommand)
	}
	sent, err := messaging.LoadMessage(context.Background(), pool, first.ID)
	if err != nil {
		t.Fatalf("read accepted Message: %v", err)
	}
	if sent.Delivery != messaging.DeliverySent ||
		sent.ProviderMessageID != "provider-message-1" ||
		sent.Version != 2 {
		t.Fatalf("provider-accepted Message = %#v", sent)
	}

	rawReceipt := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.finalized","id":"message-event-delivered","occurred_at":"%s","payload":{"id":"provider-message-1","from":{"phone_number":"+17275550100"},"to":[{"phone_number":"+17275550199","status":"delivered"}]}},"meta":{"attempt":1}}`,
		now.Format(time.RFC3339),
	))
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	signature := base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), rawReceipt...),
	))
	receipt, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		providerCommand.CallbackToken,
		rawReceipt,
		timestamp,
		signature,
	)
	if err != nil {
		t.Fatalf("receive delivery webhook: %v", err)
	}
	duplicate, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		providerCommand.CallbackToken,
		rawReceipt,
		timestamp,
		signature,
	)
	if err != nil {
		t.Fatalf("receive duplicate delivery webhook: %v", err)
	}
	if receipt.Duplicate || !duplicate.Duplicate {
		t.Fatalf("delivery receipts = %#v, %#v", receipt, duplicate)
	}
	retryTimestamp := fmt.Sprintf("%d", time.Now().Add(time.Second).Unix())
	retriedRawReceipt := []byte(fmt.Sprintf(
		`{"meta":{"attempt":2},"data":{"payload":{"to":[{"status":"delivered","phone_number":"+17275550199"}],"from":{"phone_number":"+17275550100"},"id":"provider-message-1"},"occurred_at":"%s","id":"message-event-delivered","event_type":"message.finalized","record_type":"event"}}`,
		now.Format(time.RFC3339),
	))
	retriedSignature := base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(retryTimestamp+"|"), retriedRawReceipt...),
	))
	retriedReceipt, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		providerCommand.CallbackToken,
		retriedRawReceipt,
		retryTimestamp,
		retriedSignature,
	)
	if err != nil || !retriedReceipt.Duplicate {
		t.Fatalf("receive newly signed provider retry = %#v, %v", retriedReceipt, err)
	}
	conflictingRawReceipt := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.finalized","id":"message-event-delivered","occurred_at":"%s","payload":{"id":"provider-message-1","from":{"phone_number":"+17275550100"},"to":[{"phone_number":"+17275550199","status":"delivery_failed"}]}}}`,
		now.Format(time.RFC3339),
	))
	conflictingSignature := base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), conflictingRawReceipt...),
	))
	if _, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		providerCommand.CallbackToken,
		conflictingRawReceipt,
		timestamp,
		conflictingSignature,
	); !errors.Is(err, messaging.ErrConflict) {
		t.Fatalf("conflicting duplicate provider event error = %v", err)
	}
	beforeProjection, err := messaging.LoadMessage(
		context.Background(),
		pool,
		first.ID,
	)
	if err != nil || beforeProjection.Delivery != messaging.DeliverySent {
		t.Fatalf(
			"Message changed before receipt projection = %#v, %v",
			beforeProjection,
			err,
		)
	}
	if _, err := pool.Exec(context.Background(), `
		UPDATE messaging_provider_receipts
		SET
			state = 'PROCESSING',
			processing_started_at = $2::timestamptz - interval '31 seconds'
		WHERE event_id = $1
	`, receipt.EventID, now); err != nil {
		t.Fatalf("simulate interrupted receipt projection: %v", err)
	}
	processed, err = moduleWorker.ProcessNextReceipt(context.Background())
	if err != nil || !processed {
		t.Fatalf("process delivery receipt = %t, %v", processed, err)
	}
	delivered, err := messaging.LoadMessage(context.Background(), pool, first.ID)
	if err != nil {
		t.Fatalf("read delivered Message: %v", err)
	}
	if delivered.Delivery != messaging.DeliveryDelivered ||
		delivered.Version != 3 {
		t.Fatalf("delivered Message = %#v", delivered)
	}
	transientRawReceipt := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.finalized","id":"message-event-transient-projection","occurred_at":"%s","payload":{"id":"provider-message-1","from":{"phone_number":"+17275550100"},"to":[{"phone_number":"+17275550199","status":"delivered"}]}}}`,
		now.Format(time.RFC3339),
	))
	transientSignature := base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), transientRawReceipt...),
	))
	transientReceipt, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		providerCommand.CallbackToken,
		transientRawReceipt,
		timestamp,
		transientSignature,
	)
	if err != nil {
		t.Fatalf("receive transient projection fixture: %v", err)
	}
	blockingTx, err := pool.Begin(context.Background())
	if err != nil {
		t.Fatalf("begin transient projection blocker: %v", err)
	}
	if _, err := blockingTx.Exec(
		context.Background(),
		`LOCK TABLE messaging_provider_commands IN ACCESS EXCLUSIVE MODE`,
	); err != nil {
		t.Fatalf("lock provider commands for transient projection: %v", err)
	}
	projectionContext, cancelProjection := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	processed, err = moduleWorker.ProcessNextReceipt(projectionContext)
	cancelProjection()
	if !processed || err == nil {
		t.Fatalf("transient receipt projection = %t, %v", processed, err)
	}
	var transientState string
	if err := pool.QueryRow(context.Background(), `
		SELECT state
		FROM messaging_provider_receipts
		WHERE event_id = $1
	`, transientReceipt.EventID).Scan(&transientState); err != nil {
		t.Fatalf("read transient receipt state: %v", err)
	}
	if transientState != "PROCESSING" {
		t.Fatalf("transient receipt state = %q, want PROCESSING", transientState)
	}
	if err := blockingTx.Rollback(context.Background()); err != nil {
		t.Fatalf("release transient projection blocker: %v", err)
	}
	now = now.Add(31 * time.Second)
	if processed, err := moduleWorker.ProcessNextReceipt(context.Background()); err != nil ||
		!processed {
		t.Fatalf("reclaim transient receipt = %t, %v", processed, err)
	}

	now = now.Add(30 * time.Second)
	unknown, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		Destination:    "+17275550199",
		Body:           "This send has an uncertain provider response.",
		IdempotencyKey: "message-send-unknown",
	})
	if err != nil {
		t.Fatalf("commit unknown-outcome Message: %v", err)
	}
	provider.sendError = messaging.ErrAmbiguous
	provider.sendResult = messaging.ProviderResult{
		MessageID: "provider-message-unknown",
	}
	processed, err = moduleWorker.ProcessNextCommand(context.Background())
	if err != nil || !processed {
		t.Fatalf("process ambiguous Message command = %t, %v", processed, err)
	}
	unknown, err = messaging.LoadMessage(context.Background(), pool, unknown.ID)
	if err != nil {
		t.Fatalf("read unknown Message: %v", err)
	}
	if unknown.Delivery != messaging.DeliveryUnknown {
		t.Fatalf("ambiguous Message = %#v", unknown)
	}
	processed, err = moduleWorker.ProcessNextCommand(context.Background())
	if err != nil || processed {
		t.Fatalf("ambiguous Message was selected for blind retry = %t, %v", processed, err)
	}
	if len(provider.commands) != 2 {
		t.Fatalf("provider command count after ambiguity = %d, want 2", len(provider.commands))
	}
	if _, _, err := module.SendAgain(
		context.Background(),
		messaging.SendAgainCommand{
			Identity:       identity,
			MessageID:      unknown.ID,
			IdempotencyKey: "message-unknown-new-attempt-without-warning",
		},
	); !errors.Is(err, messaging.ErrConflict) {
		t.Fatalf("unknown new attempt without warning error = %v", err)
	}
	provider.reconcileResult = messaging.ProviderResult{
		MessageID: "provider-message-unknown",
		State:     messaging.DeliveryDelivered,
	}
	reconciled, err := moduleWorker.ReconcileNextCommand(context.Background())
	if err != nil || !reconciled {
		t.Fatalf("reconcile unknown Message = %t, %v", reconciled, err)
	}
	unknown, err = messaging.LoadMessage(context.Background(), pool, unknown.ID)
	if err != nil || unknown.Delivery != messaging.DeliveryDelivered {
		t.Fatalf("provider-reconciled Message = %#v, %v", unknown, err)
	}
	if _, err := pool.Exec(context.Background(), `
		UPDATE messaging_provider_commands
		SET
			state = 'UNKNOWN',
			next_attempt_at = $2,
			reconcile_until = $2::timestamptz + interval '1 hour'
		WHERE message_id = $1
	`, unknown.ID, now); err != nil {
		t.Fatalf("prepare contradictory reconciliation: %v", err)
	}
	provider.reconcileResult = messaging.ProviderResult{
		MessageID: "provider-message-unknown",
		State:     messaging.DeliveryFailed,
	}
	if reconciled, err := moduleWorker.ReconcileNextCommand(context.Background()); err != nil ||
		!reconciled {
		t.Fatalf("reconcile contradictory Message = %t, %v", reconciled, err)
	}
	var contradictoryState, contradictoryCode string
	var contradictoryNext time.Time
	if err := pool.QueryRow(context.Background(), `
		SELECT state, last_error_code, next_attempt_at
		FROM messaging_provider_commands
		WHERE message_id = $1
	`, unknown.ID).Scan(
		&contradictoryState,
		&contradictoryCode,
		&contradictoryNext,
	); err != nil {
		t.Fatalf("read contradictory reconciliation: %v", err)
	}
	if contradictoryState != "UNKNOWN" ||
		contradictoryCode != "CONTRADICTORY_TERMINAL_EVIDENCE" ||
		!contradictoryNext.After(now) {
		t.Fatalf(
			"contradictory reconciliation = %q/%q at %s",
			contradictoryState,
			contradictoryCode,
			contradictoryNext,
		)
	}

	now = now.Add(time.Minute)
	rawInbound := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.received","id":"message-event-inbound","occurred_at":"%s","payload":{"id":"provider-inbound-1","from":{"phone_number":"+17275550199"},"to":[{"phone_number":"+17275550100","status":"webhook_delivered"}],"text":"Thanks, I will pick them up."}}}`,
		now.Format(time.RFC3339),
	))
	timestamp = fmt.Sprintf("%d", time.Now().Unix())
	signature = base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), rawInbound...),
	))
	if _, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		"",
		rawInbound,
		timestamp,
		signature,
	); err != nil {
		t.Fatalf("receive inbound Message: %v", err)
	}
	processed, err = moduleWorker.ProcessNextReceipt(context.Background())
	if err != nil || !processed {
		t.Fatalf("process inbound Message = %t, %v", processed, err)
	}
	if _, err := moduleProvider.ReceiveWebhook(context.Background(), "", rawInbound, timestamp, signature); err != nil {
		t.Fatalf("replay inbound Message: %v", err)
	}
	var reviewVersion int64
	if err := pool.QueryRow(context.Background(), `SELECT version FROM work_tasks WHERE origin='INBOUND_MESSAGE_REVIEW'`).Scan(&reviewVersion); err != nil || reviewVersion != 1 {
		t.Fatalf("duplicate inbound changed review version: %d %v", reviewVersion, err)
	}
	timelineMessages := phoneTimelineMessages(t, reads, identity, authorization.Practice.ID, "+17275550199")
	if len(timelineMessages) != 3 ||
		timelineMessages[0].ID != first.ID ||
		timelineMessages[2].ProviderMessageID != "provider-inbound-1" ||
		timelineMessages[2].Direction != messaging.DirectionInbound ||
		timelineMessages[2].Body != "Thanks, I will pick them up." {
		t.Fatalf("phone timeline Messages = %#v", timelineMessages)
	}
	inbound := timelineMessages[2]
	newerPage, err := reads.QueryPhoneTimeline(
		context.Background(),
		workspace.QueryPhoneTimelineCommand{
			Identity:   identity,
			PracticeID: authorization.Practice.ID,
			Phone:      "+17275550199",
			Limit:      2,
		},
	)
	if err != nil || len(newerPage.Items) != 2 || newerPage.NextCursor == "" {
		t.Fatalf("newer timeline page = %#v, %v", newerPage, err)
	}
	olderPage, err := reads.QueryPhoneTimeline(
		context.Background(),
		workspace.QueryPhoneTimelineCommand{
			Identity:   identity,
			PracticeID: authorization.Practice.ID,
			Phone:      "+17275550199",
			Cursor:     newerPage.NextCursor,
			Limit:      2,
		},
	)
	if err != nil ||
		len(olderPage.Items) == 0 ||
		olderPage.Items[0].ID == newerPage.Items[0].ID ||
		olderPage.Items[0].ID == newerPage.Items[1].ID {
		t.Fatalf("older timeline page = %#v, %v", olderPage, err)
	}
	var taskCount int
	if err := pool.QueryRow(
		context.Background(),
		`SELECT count(*) FROM work_tasks`,
	).Scan(&taskCount); err != nil {
		t.Fatalf("count Tasks after inbound Message: %v", err)
	}
	if taskCount != 1 {
		t.Fatalf("inbound Message review Task count = %d, want 1", taskCount)
	}

	now = now.Add(time.Minute)
	queued, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		ThreadID:       first.Thread.ID,
		Body:           "This queued Message must yield to provider opt-out evidence.",
		IdempotencyKey: "message-before-stop",
	})
	if err != nil {
		t.Fatalf("queue Message before STOP: %v", err)
	}
	var reviewUpdatedBeforeStop time.Time
	if err := pool.QueryRow(context.Background(), `SELECT updated_at FROM work_tasks WHERE origin='INBOUND_MESSAGE_REVIEW'`).Scan(&reviewUpdatedBeforeStop); err != nil {
		t.Fatalf("read review clock before STOP: %v", err)
	}
	rawStop := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.received","id":"message-event-stop","occurred_at":"%s","payload":{"id":"provider-inbound-stop","from":{"phone_number":"+17275550199"},"to":[{"phone_number":"+17275550100","status":"delivered"}],"text":"STOP","record_type":"message","direction":"inbound"}}}`,
		now.Format(time.RFC3339),
	))
	timestamp = fmt.Sprintf("%d", time.Now().Unix())
	signature = base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), rawStop...),
	))
	if _, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		"",
		rawStop,
		timestamp,
		signature,
	); err != nil {
		t.Fatalf("receive STOP: %v", err)
	}
	if processed, err := moduleWorker.ProcessNextReceipt(context.Background()); err != nil ||
		!processed {
		t.Fatalf("process STOP = %t, %v", processed, err)
	}
	queued, err = messaging.LoadMessage(context.Background(), pool, queued.ID)
	if err != nil ||
		queued.Delivery != messaging.DeliveryFailed ||
		queued.SafeFailureCode != "OUTBOUND_BLOCKED" {
		t.Fatalf("queued Message after STOP = %#v, %v", queued, err)
	}
	if _, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		ThreadID:       first.Thread.ID,
		Body:           "This must stay blocked.",
		IdempotencyKey: "message-after-stop",
	}); !errors.Is(err, messaging.ErrBlocked) {
		t.Fatalf("send after STOP error = %v, want blocked", err)
	}
	now = now.Add(time.Minute)
	rawStart := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.received","id":"message-event-start","occurred_at":"%s","payload":{"id":"provider-inbound-start","from":{"phone_number":"+17275550199"},"to":[{"phone_number":"+17275550100","status":"delivered"}],"text":"START"}}}`,
		now.Format(time.RFC3339),
	))
	timestamp = fmt.Sprintf("%d", time.Now().Unix())
	signature = base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), rawStart...),
	))
	if _, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		"",
		rawStart,
		timestamp,
		signature,
	); err != nil {
		t.Fatalf("receive START: %v", err)
	}
	if processed, err := moduleWorker.ProcessNextReceipt(context.Background()); err != nil ||
		!processed {
		t.Fatalf("process START = %t, %v", processed, err)
	}
	now = now.Add(2 * time.Minute)
	newerStopAt := now
	rawNewerStop := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.received","id":"message-event-newer-stop","occurred_at":"%s","payload":{"id":"provider-inbound-newer-stop","from":{"phone_number":"+17275550199"},"to":[{"phone_number":"+17275550100"}],"text":"STOP"}}}`,
		newerStopAt.Format(time.RFC3339),
	))
	timestamp = fmt.Sprintf("%d", time.Now().Unix())
	signature = base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), rawNewerStop...),
	))
	if _, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		"",
		rawNewerStop,
		timestamp,
		signature,
	); err != nil {
		t.Fatalf("receive newer STOP: %v", err)
	}
	if processed, err := moduleWorker.ProcessNextReceipt(context.Background()); err != nil ||
		!processed {
		t.Fatalf("process newer STOP = %t, %v", processed, err)
	}
	now = now.Add(time.Minute)
	rawOlderStart := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.received","id":"message-event-older-start","occurred_at":"%s","payload":{"id":"provider-inbound-older-start","from":{"phone_number":"+17275550199"},"to":[{"phone_number":"+17275550100"}],"text":"START"}}}`,
		newerStopAt.Add(-time.Minute).Format(time.RFC3339),
	))
	timestamp = fmt.Sprintf("%d", time.Now().Unix())
	signature = base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), rawOlderStart...),
	))
	if _, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		"",
		rawOlderStart,
		timestamp,
		signature,
	); err != nil {
		t.Fatalf("receive reordered older START: %v", err)
	}
	if processed, err := moduleWorker.ProcessNextReceipt(context.Background()); err != nil ||
		!processed {
		t.Fatalf("process reordered older START = %t, %v", processed, err)
	}
	timelineMessages = phoneTimelineMessages(t, reads, identity, authorization.Practice.ID, "+17275550199")
	if latest := timelineMessages[len(timelineMessages)-1]; latest.Body != "STOP" {
		t.Fatalf("reordered latest Message projection = %#v", latest)
	}
	rawEqualStart := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.received","id":"zzzz-message-event-equal-start","occurred_at":"%s","payload":{"id":"provider-inbound-equal-start","from":{"phone_number":"+17275550199"},"to":[{"phone_number":"+17275550100"}],"text":"START"}}}`,
		newerStopAt.Format(time.RFC3339),
	))
	signature = base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), rawEqualStart...),
	))
	if _, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		"",
		rawEqualStart,
		timestamp,
		signature,
	); err != nil {
		t.Fatalf("receive equal-time START: %v", err)
	}
	if processed, err := moduleWorker.ProcessNextReceipt(context.Background()); err != nil ||
		!processed {
		t.Fatalf("process equal-time START = %t, %v", processed, err)
	}
	if _, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		ThreadID:       first.Thread.ID,
		Body:           "Reordered START must not undo the newer STOP.",
		IdempotencyKey: "message-after-reordered-start",
	}); !errors.Is(err, messaging.ErrBlocked) {
		t.Fatalf("send after reordered START error = %v, want blocked", err)
	}
	rawNewestStart := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.received","id":"message-event-newest-start","occurred_at":"%s","payload":{"id":"provider-inbound-newest-start","from":{"phone_number":"+17275550199"},"to":[{"phone_number":"+17275550100"}],"text":"START"}}}`,
		now.Format(time.RFC3339),
	))
	signature = base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), rawNewestStart...),
	))
	if _, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		"",
		rawNewestStart,
		timestamp,
		signature,
	); err != nil {
		t.Fatalf("receive newest START: %v", err)
	}
	if processed, err := moduleWorker.ProcessNextReceipt(context.Background()); err != nil ||
		!processed {
		t.Fatalf("process newest START = %t, %v", processed, err)
	}
	var reviewUpdatedAfterStart time.Time
	if err := pool.QueryRow(context.Background(), `SELECT updated_at FROM work_tasks WHERE origin='INBOUND_MESSAGE_REVIEW' AND state='OPEN'`).Scan(&reviewUpdatedAfterStart); err != nil || !reviewUpdatedAfterStart.Equal(reviewUpdatedBeforeStop) {
		t.Fatalf("review clock after STOP and START texts = %s, %v; want it left at %s so they do not keep the review alive", reviewUpdatedAfterStart, err, reviewUpdatedBeforeStop)
	}
	newAttempt, newAttemptStatus, err := module.SendAgain(
		context.Background(),
		messaging.SendAgainCommand{
			Identity:       identity,
			MessageID:      queued.ID,
			IdempotencyKey: "message-failed-new-attempt",
		},
	)
	if err != nil ||
		newAttemptStatus != messaging.MessageCreated ||
		newAttempt.ID == queued.ID ||
		newAttempt.RetryOfMessageID != queued.ID ||
		newAttempt.Body != queued.Body {
		t.Fatalf(
			"failed Message new attempt = %#v, %q, %v",
			newAttempt,
			newAttemptStatus,
			err,
		)
	}
	secondAttempt, secondAttemptStatus, err := module.SendAgain(
		context.Background(),
		messaging.SendAgainCommand{
			Identity:       identity,
			MessageID:      queued.ID,
			IdempotencyKey: "message-failed-second-new-attempt",
		},
	)
	if err != nil ||
		secondAttemptStatus != messaging.MessageDuplicate ||
		secondAttempt.ID != newAttempt.ID {
		t.Fatalf("second new attempt = %#v, %q, %v", secondAttempt, secondAttemptStatus, err)
	}
	lockedAttempt, lockedAttemptStatus, err := module.Send(
		context.Background(),
		messaging.SendCommand{
			Identity:         identity,
			PracticeID:       queued.Thread.PracticeID,
			LocationID:       queued.Thread.LocationID,
			ThreadID:         queued.Thread.ID,
			Destination:      queued.Destination,
			Body:             queued.Body,
			TaskID:           queued.TaskID,
			RetryOfMessageID: queued.ID,
			IdempotencyKey:   "message-failed-locked-new-attempt",
		},
	)
	if err != nil ||
		lockedAttemptStatus != messaging.MessageDuplicate ||
		lockedAttempt.ID != newAttempt.ID {
		t.Fatalf("locked new attempt = %#v, %q, %v", lockedAttempt, lockedAttemptStatus, err)
	}
	replayedAttempt, replayedAttemptStatus, err := module.SendAgain(
		context.Background(),
		messaging.SendAgainCommand{
			Identity:       identity,
			MessageID:      queued.ID,
			IdempotencyKey: "message-failed-new-attempt",
		},
	)
	if err != nil ||
		replayedAttemptStatus != messaging.MessageDuplicate ||
		replayedAttempt.ID != newAttempt.ID {
		t.Fatalf(
			"replayed new attempt = %#v, %q, %v",
			replayedAttempt,
			replayedAttemptStatus,
			err,
		)
	}
	for name, attempt := range map[string]messaging.Message{
		"new attempt": newAttempt, "second attempt": secondAttempt,
		"locked attempt": lockedAttempt, "replayed attempt": replayedAttempt,
	} {
		if attempt.CreatedBy == nil || attempt.CreatedBy.Email != identity.Email {
			t.Fatalf("%s sender = %#v, want %q", name, attempt.CreatedBy, identity.Email)
		}
	}
	var attemptsOfFailedMessage int
	if err := pool.QueryRow(context.Background(), `
		SELECT count(*) FROM messaging_messages WHERE retry_of_message_id = $1
	`, queued.ID).Scan(&attemptsOfFailedMessage); err != nil || attemptsOfFailedMessage != 1 {
		t.Fatalf("new attempts of failed Message = %d, %v; want 1", attemptsOfFailedMessage, err)
	}

	if err := pool.QueryRow(context.Background(), `SELECT version FROM work_tasks WHERE origin='INBOUND_MESSAGE_REVIEW'`).Scan(&reviewVersion); err != nil || reviewVersion != 1 {
		t.Fatalf("STOP/START changed review work: %d %v", reviewVersion, err)
	}
	followUp, status, err := module.CreateFollowUpTask(
		context.Background(),
		messaging.CreateFollowUpTaskCommand{
			Identity:  identity,
			MessageID: inbound.ID,
		},
	)
	if err != nil {
		t.Fatalf("create Message follow-up Task: %v", err)
	}
	replayedFollowUp, replayedStatus, err := module.CreateFollowUpTask(
		context.Background(),
		messaging.CreateFollowUpTaskCommand{
			Identity:  identity,
			MessageID: inbound.ID,
		},
	)
	if err != nil {
		t.Fatalf("replay Message follow-up Task: %v", err)
	}
	if status != work.TaskCreated ||
		replayedStatus != work.TaskDuplicate ||
		replayedFollowUp.ID != followUp.ID {
		t.Fatalf(
			"Message Task receipts = (%q, %q, %q), want created, duplicate, %q",
			status,
			replayedStatus,
			replayedFollowUp.ID,
			followUp.ID,
		)
	}
	if followUp.Origin != work.TaskOriginStaffMessageFollowUp ||
		followUp.State != work.TaskOpen ||
		followUp.Title != "Follow up on text" ||
		followUp.MessageID != inbound.ID ||
		followUp.MessageThreadID != first.Thread.ID ||
		followUp.LocationID != authorization.Locations[0].ID ||
		followUp.Phone != "+17275550199" {
		t.Fatalf("Message follow-up Task = %#v", followUp)
	}
	taskProjection, err := reads.ReadTask(context.Background(), identity, followUp.ID)
	if err != nil || taskProjection.ConversationThreadID != first.Thread.ID {
		t.Fatalf("OPEN Task conversation projection = %#v, %v", taskProjection, err)
	}
	timelineWithTask, err := reads.QueryPhoneTimeline(
		context.Background(),
		workspace.QueryPhoneTimelineCommand{
			Identity:   identity,
			PracticeID: authorization.Practice.ID,
			Phone:      "+17275550199",
		},
	)
	if err != nil {
		t.Fatalf("query timeline with Task: %v", err)
	}
	taskCards := 0
	messageLinked := false
	for _, item := range timelineWithTask.Items {
		if item.Type == "TASK" && item.Task.ID == followUp.ID {
			taskCards++
			if item.TaskActivity != "TASK_CREATED" || item.Task.State != work.TaskOpen {
				t.Fatalf("conversation Task card = %#v", item)
			}
		}
		if item.Type == "MESSAGE" && item.Message.ID == inbound.ID {
			messageLinked = item.Message.TaskID == followUp.ID
		}
	}
	if taskCards != 1 {
		t.Fatalf("conversation Task card count = %d", taskCards)
	}
	if !messageLinked {
		t.Fatal("source Message was not linked to its follow-up Task")
	}
	var secondLocationID string
	if err := pool.QueryRow(context.Background(), `
		SELECT id::text
		FROM access_locations
		WHERE practice_id = $1 AND provisioning_key = 'message-office-two'
	`, authorization.Practice.ID).Scan(&secondLocationID); err != nil {
		t.Fatalf("read second Location: %v", err)
	}
	for index, locationID := range []string{
		authorization.Locations[0].ID,
		secondLocationID,
	} {
		callAt := now.Add(time.Duration(index+1) * time.Second)
		if _, err := pool.Exec(context.Background(), `
			WITH handoff AS (
				INSERT INTO human_calling_handoffs (
					service_subject,
					practice_id,
					location_id,
					source_call_id,
					idempotency_key,
					input_fingerprint,
					phone,
					phone_source,
					expires_at,
					created_at
				)
				VALUES (
					'messaging-timeline',
					$1,
					$2,
					$3,
					$3,
					$4,
					'+17275550199',
					'fixture',
					$5::timestamptz + interval '1 hour',
					$5
				)
				RETURNING id
			)
			INSERT INTO human_calling_calls (
				source_handoff_id,
				practice_id,
				location_id,
				caller_phone,
				terminal_outcome,
				ended_at,
				created_at,
				updated_at
			)
			SELECT
				id,
				$1,
				$2,
				'+17275550199',
				'RESOLVED',
				$5::timestamptz + interval '10 seconds',
				$5,
				$5
			FROM handoff
		`, authorization.Practice.ID, locationID,
			fmt.Sprintf("messaging-timeline-call-%d", index),
			bytes.Repeat([]byte{byte(index + 1)}, 32),
			callAt,
		); err != nil {
			t.Fatalf("seed exact-phone Call %d: %v", index, err)
		}
		if _, err := pool.Exec(context.Background(), `
			INSERT INTO human_calling_call_legs (
				call_id, role, sequence, state, provider_call_control_id,
				provider_call_leg_id, provider_call_session_id, ending_at, ended_at,
				created_at, updated_at
			)
			SELECT id, 'CALLER', 1, 'ENDED', $1 || '-control', $1 || '-leg',
				$1 || '-session', $2::timestamptz + interval '10 seconds',
				$2::timestamptz + interval '10 seconds', $2,
				$2::timestamptz + interval '10 seconds'
			FROM human_calling_calls
			WHERE source_handoff_id = (
				SELECT id FROM human_calling_handoffs WHERE source_call_id = $1
			)
		`, fmt.Sprintf("messaging-timeline-call-%d", index), callAt); err != nil {
			t.Fatalf("seed exact-phone Caller CallLeg %d: %v", index, err)
		}
		if _, err := pool.Exec(context.Background(), `
			INSERT INTO human_calling_call_legs (
				call_id, role, sequence, staff_subject, state,
				provider_call_control_id, provider_call_leg_id,
				provider_call_session_id, ending_at, ended_at, created_at, updated_at
			)
			SELECT id, 'STAFF', 1, $3, 'ENDED', $1 || '-staff-control',
				$1 || '-staff-leg', $1 || '-staff-session',
				$2::timestamptz + interval '9 seconds',
				$2::timestamptz + interval '9 seconds', $2,
				$2::timestamptz + interval '9 seconds'
			FROM human_calling_calls
			WHERE source_handoff_id = (
				SELECT id FROM human_calling_handoffs WHERE source_call_id = $1
			)
		`, fmt.Sprintf("messaging-timeline-call-%d", index), callAt,
			identity.Subject); err != nil {
			t.Fatalf("seed unbridged Staff CallLeg %d: %v", index, err)
		}
	}
	timelineWithCall, err := reads.QueryPhoneTimeline(
		context.Background(),
		workspace.QueryPhoneTimelineCommand{
			Identity:   identity,
			PracticeID: authorization.Practice.ID,
			Phone:      "+17275550199",
		},
	)
	if err != nil {
		t.Fatalf("query timeline with Call: %v", err)
	}
	callLocations := map[string]bool{}
	for _, item := range timelineEvidence(timelineWithCall.Items) {
		if item.Type == "CALL" {
			callLocations[item.Call.LocationID] = true
			if item.Call.Direction != "INBOUND" ||
				item.Call.Outcome != humancalling.CallResolved ||
				item.Call.AnsweredByEmail != "" {
				t.Fatalf("conversation Call card = %#v", item)
			}
		}
	}
	if len(callLocations) != 2 ||
		!callLocations[authorization.Locations[0].ID] ||
		!callLocations[secondLocationID] {
		t.Fatalf("exact-phone Call Locations = %#v", callLocations)
	}

	now = now.Add(time.Minute)
	linked, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		ThreadID:       first.Thread.ID,
		TaskID:         followUp.ID,
		Body:           "I have set the records aside for you.",
		IdempotencyKey: "message-task-send-1",
	})
	if err != nil {
		t.Fatalf("send from OPEN Task: %v", err)
	}
	if linked.TaskID != followUp.ID ||
		linked.Thread.ID != first.Thread.ID ||
		linked.Destination != "+17275550199" {
		t.Fatalf("Task-linked Message = %#v", linked)
	}
	completed, err := workModule.CompleteTask(
		context.Background(),
		work.CompleteTaskCommand{
			Reason:          work.CloseReasonDone,
			Identity:        identity,
			TaskID:          followUp.ID,
			ExpectedVersion: followUp.Version,
		},
	)
	if err != nil {
		t.Fatalf("complete Message Task: %v", err)
	}
	completedProjection, err := reads.ReadTask(context.Background(), identity, completed.ID)
	if err != nil || completedProjection.State != work.TaskCompleted {
		t.Fatalf("COMPLETED Task projection = %#v, %v", completedProjection, err)
	}
	timelineWithTask, err = reads.QueryPhoneTimeline(
		context.Background(),
		workspace.QueryPhoneTimelineCommand{
			Identity:   identity,
			PracticeID: authorization.Practice.ID,
			Phone:      "+17275550199",
		},
	)
	if err != nil {
		t.Fatalf("query timeline with completed Task: %v", err)
	}
	completedActivity := false
	for _, item := range timelineWithTask.Items {
		if item.Type == "TASK" && item.Task.ID == completed.ID {
			if item.Task.State != work.TaskCompleted {
				t.Fatalf("completed conversation Task card = %#v", item)
			}
			completedActivity = completedActivity || item.TaskActivity == "TASK_COMPLETED"
		}
	}
	if !completedActivity {
		t.Fatal("conversation omitted the Task completion Activity")
	}
	if _, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		ThreadID:       first.Thread.ID,
		TaskID:         followUp.ID,
		Body:           "This must not send from a completed Task.",
		IdempotencyKey: "message-task-send-completed",
	}); !errors.Is(err, messaging.ErrConflict) {
		t.Fatalf("completed Task send error = %v, want conflict", err)
	}
	reopened, err := workModule.ReopenTask(
		context.Background(),
		work.ReopenTaskCommand{
			Identity:        identity,
			TaskID:          followUp.ID,
			ExpectedVersion: completed.Version,
		},
	)
	if err != nil || reopened.State != work.TaskOpen {
		t.Fatalf("reopen Message Task = %#v, %v", reopened, err)
	}
	if _, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		ThreadID:       first.Thread.ID,
		TaskID:         followUp.ID,
		Body:           "The reopened Task can continue explicitly.",
		IdempotencyKey: "message-task-send-reopened",
	}); err != nil {
		t.Fatalf("send from reopened Task: %v", err)
	}

	secondLocationMessage, _, err := module.Send(
		context.Background(),
		messaging.SendCommand{
			Identity:       identity,
			PracticeID:     authorization.Practice.ID,
			LocationID:     secondLocationID,
			Destination:    "+17275550199",
			Body:           "This is the other office's conversation.",
			IdempotencyKey: "message-location-two",
		},
	)
	if err != nil {
		t.Fatalf("send from second Location: %v", err)
	}
	if secondLocationMessage.Thread.ID == first.Thread.ID ||
		secondLocationMessage.Thread.OfficePhone != "+17275550101" {
		t.Fatalf("second Location Message = %#v", secondLocationMessage)
	}
	phoneTimeline, err := reads.QueryPhoneTimeline(
		context.Background(),
		workspace.QueryPhoneTimelineCommand{
			Identity: identity, PracticeID: authorization.Practice.ID,
			Phone: "+17275550199",
		},
	)
	if err != nil {
		t.Fatalf("query cross-Location phone timeline: %v", err)
	}
	taskActivities := map[string]bool{}
	locations := map[string]bool{}
	for _, item := range phoneTimeline.Items {
		switch item.Type {
		case "MESSAGE":
			locations[item.Message.Thread.LocationName] = true
		case "CALL":
			locations[item.Call.LocationName] = true
		case "TASK":
			locations[item.Task.LocationName] = true
			taskActivities[item.TaskActivity] = true
		}
	}
	for _, activity := range []string{"TASK_CREATED", "TASK_COMPLETED", "TASK_REOPENED"} {
		if !taskActivities[activity] {
			t.Fatalf("phone timeline omitted %s: %#v", activity, taskActivities)
		}
	}
	if !locations[authorization.Locations[0].Name] || !locations["Message Office Two"] {
		t.Fatalf("phone timeline Location provenance = %#v", locations)
	}
	threadLocations := map[string]string{}
	for _, item := range phoneTimeline.Items {
		if item.Type == "MESSAGE" {
			threadLocations[item.Message.Thread.ID] = item.Message.Thread.LocationID
		}
	}
	if len(threadLocations) != 2 ||
		threadLocations[first.Thread.ID] != authorization.Locations[0].ID ||
		threadLocations[secondLocationMessage.Thread.ID] != secondLocationID {
		t.Fatalf("phone timeline Thread provenance = %#v", threadLocations)
	}

	aiTask, status, err := workModule.CreateAITask(
		context.Background(),
		work.CreateAITaskCommand{
			Service: access.ServiceIdentity{
				Subject:       "message-ai-service",
				PracticeID:    authorization.Practice.ID,
				LocationScope: access.LocationScopeAll,
				Capabilities: []access.ServiceCapability{
					access.ServiceCapabilityCreateTask,
				},
			},
			OfficeKey:      "message-office",
			OfficePhone:    "+17275550100",
			SourceCallID:   "message-ai-task-source",
			IdempotencyKey: "message-ai-task",
			Phone:          "+17275550155",
			CallerName:     "Task caller",
			Summary:        "Send the requested information.",
			Message:        "The caller asked the office to text an update.",
			Category:       work.TaskCategoryDocumentation,
			Urgency:        work.TaskUrgencyNormal,
		},
	)
	if err != nil || status != work.TaskCreated {
		t.Fatalf("create unthreaded AI Task = %#v, %q, %v", aiTask, status, err)
	}
	taskMessage, _, err := module.Send(
		context.Background(),
		messaging.SendCommand{
			Identity:       identity,
			PracticeID:     aiTask.PracticeID,
			LocationID:     aiTask.LocationID,
			Destination:    aiTask.Phone,
			TaskID:         aiTask.ID,
			Body:           "Here is the update you requested.",
			IdempotencyKey: "message-ai-task-first-send",
		},
	)
	if err != nil {
		t.Fatalf("send first Message from unthreaded Task: %v", err)
	}
	if taskMessage.TaskID != aiTask.ID ||
		taskMessage.Thread.ExternalPhone != aiTask.Phone ||
		taskMessage.Thread.LocationID != aiTask.LocationID {
		t.Fatalf("first unthreaded Task Message = %#v", taskMessage)
	}

	completedAITask, err := workModule.CompleteTask(
		context.Background(),
		work.CompleteTaskCommand{
			Reason:          work.CloseReasonDone,
			Identity:        identity,
			TaskID:          aiTask.ID,
			ExpectedVersion: aiTask.Version,
		},
	)
	if err != nil {
		t.Fatalf("complete Task with conversation: %v", err)
	}
	completedPage, err := reads.ReadTask(context.Background(), identity, completedAITask.ID)
	if err != nil ||
		completedPage.ConversationThreadID != taskMessage.Thread.ID {
		t.Fatalf(
			"completed Task conversation projection = %#v, %v",
			completedPage,
			err,
		)
	}
}

func timelineEvidence(items []workspace.TimelineItem) []workspace.TimelineItem {
	var evidence []workspace.TimelineItem
	for _, item := range items {
		if item.Type == "CALL_HISTORY" {
			evidence = append(evidence, item.Entries...)
		} else {
			evidence = append(evidence, item)
		}
	}
	return evidence
}

func phoneTimelineMessages(
	t *testing.T,
	reads *workspace.Module,
	identity access.Identity,
	practiceID string,
	phone string,
) []messaging.Message {
	t.Helper()
	page, err := reads.QueryPhoneTimeline(
		context.Background(),
		workspace.QueryPhoneTimelineCommand{
			Identity:   identity,
			PracticeID: practiceID,
			Phone:      phone,
		},
	)
	if err != nil {
		t.Fatalf("query phone timeline: %v", err)
	}
	messages := []messaging.Message{}
	for _, item := range page.Items {
		if item.Type == "MESSAGE" {
			messages = append(messages, item.Message)
		}
	}
	return messages
}

func TestAttachmentLifecycleKeepsBytesPrivateAndMessageMembershipImmutable(
	t *testing.T,
) {
	db := testdb.Open(t)
	pool := db.Owner
	now := time.Date(2026, time.July, 29, 15, 0, 0, 0, time.UTC)
	accessModule := access.New(db.As(testdb.Portal), func() time.Time { return now })
	_, err := access.New(pool, func() time.Time { return now }).Provision(context.Background(), access.Provisioning{
		Environment: "test",
		RequestedBy: "messaging-attachment-test",
		Practices: []access.PracticeProvision{{
			Key:  "attachment-practice",
			Name: "Attachment Practice",
			Locations: []access.LocationProvision{{
				Key:  "attachment-office",
				Name: "Attachment Office",
			}},
			AccessGrants: []access.AccessGrantProvision{{
				Key:           "attachment-user",
				Email:         "attachment@message.test",
				Role:          access.RoleStaff,
				LocationScope: access.LocationScopeAll,
			}},
		}},
	})
	if err != nil {
		t.Fatalf("provision attachment fixture: %v", err)
	}
	identity := access.Identity{
		Subject:       "attachment-user-subject",
		Email:         "attachment@message.test",
		EmailVerified: true,
	}
	authorization := testaccess.Activate(t, accessModule, identity)
	var mediaAvailable bool
	pdf := append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte("safe-pdf"), 900*1024/8)...)
	mediaServer := httptest.NewTLSServer(http.HandlerFunc(func(
		response http.ResponseWriter,
		_ *http.Request,
	) {
		if !mediaAvailable {
			response.WriteHeader(http.StatusGone)
			return
		}
		response.Header().Set("Content-Type", "application/pdf")
		_, _ = response.Write(pdf)
	}))
	defer mediaServer.Close()
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("create attachment webhook key: %v", err)
	}
	memoryStore := messaging.NewMemoryAttachmentStore()
	store := &deleteFailingAttachmentStore{
		AttachmentObjectStore: memoryStore,
	}
	provider := &providerFixture{}
	moduleConfig := messaging.Config{
		WebhookPublicKeys:  [][]byte{publicKey},
		AttachmentStore:    store,
		MediaPublicBaseURL: "https://ingress.example/v1/provider/messaging-media",
		MediaSigningKey:    bytes.Repeat([]byte{7}, 32),
		MediaURLTTL:        5 * time.Minute,
		HTTPClient:         mediaServer.Client(),
	}
	module := messaging.New(
		db.As(testdb.Portal),
		accessModule,
		work.New(db.As(testdb.Portal), accessModule, func() time.Time { return now }),
		provider,
		moduleConfig,
		func() time.Time { return now },
	)
	moduleWorker := messaging.New(
		db.As(testdb.Worker),
		accessModule,
		work.New(db.As(testdb.Worker), accessModule, func() time.Time { return now }),
		provider,
		moduleConfig,
		func() time.Time { return now },
	)
	moduleProvider := messaging.New(
		db.As(testdb.Provider),
		accessModule,
		work.New(db.As(testdb.Provider), accessModule, func() time.Time { return now }),
		provider,
		moduleConfig,
		func() time.Time { return now },
	)
	reads := workspace.New(db.As(testdb.Portal), accessModule)
	if err := messaging.New(
		pool,
		accessModule,
		work.New(pool, accessModule, func() time.Time { return now }),
		provider,
		moduleConfig,
		func() time.Time { return now },
	).Provision(context.Background(), []messaging.LocationProvision{{
		PracticeKey:        "attachment-practice",
		LocationKey:        "attachment-office",
		Sender:             "+17275550110",
		MessagingProfileID: "attachment-profile",
	}}); err != nil {
		t.Fatalf("provision attachment sender: %v", err)
	}
	png := append(
		[]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'},
		bytes.Repeat([]byte{0}, 64)...,
	)
	if _, err := module.UploadAttachment(
		context.Background(),
		messaging.UploadAttachmentCommand{
			Identity:     identity,
			PracticeID:   authorization.Practice.ID,
			LocationID:   authorization.Locations[0].ID,
			FileName:     "not-really.pdf",
			DeclaredType: "application/pdf",
			Content:      png,
		},
	); !errors.Is(err, messaging.ErrInvalidInput) {
		t.Fatalf("mismatched attachment error = %v", err)
	}
	pending, err := module.UploadAttachment(
		context.Background(),
		messaging.UploadAttachmentCommand{
			Identity:     identity,
			PracticeID:   authorization.Practice.ID,
			LocationID:   authorization.Locations[0].ID,
			FileName:     "photo.png",
			DeclaredType: "image/png",
			Content:      png,
		},
	)
	if err != nil {
		t.Fatalf("upload private attachment: %v", err)
	}
	if _, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		Destination:    "wrong +1 727 555 0119",
		AttachmentID:   pending.ID,
		IdempotencyKey: "attachment-invalid-destination",
	}); !errors.Is(err, messaging.ErrInvalidInput) {
		t.Fatalf("attachment malformed destination error = %v", err)
	}
	var pendingState messaging.AttachmentState
	var pendingMessageID *string
	var rejectedMessageCount, rejectedCommandCount int
	if err := pool.QueryRow(context.Background(), `
		SELECT
			attachment.state,
			attachment.message_id::text,
			(SELECT count(*) FROM messaging_messages),
			(SELECT count(*) FROM messaging_provider_commands)
		FROM messaging_attachments attachment
		WHERE attachment.id = $1
	`, pending.ID).Scan(
		&pendingState,
		&pendingMessageID,
		&rejectedMessageCount,
		&rejectedCommandCount,
	); err != nil {
		t.Fatalf("inspect attachment after rejected destination: %v", err)
	}
	if pendingState != messaging.AttachmentPending ||
		pendingMessageID != nil ||
		rejectedMessageCount != 0 ||
		rejectedCommandCount != 0 {
		t.Fatalf(
			"rejected attachment send = state %q message %v rows %d/%d",
			pendingState,
			pendingMessageID,
			rejectedMessageCount,
			rejectedCommandCount,
		)
	}
	outbound, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		Destination:    "+17275550119",
		AttachmentID:   pending.ID,
		IdempotencyKey: "attachment-message-1",
	})
	if err != nil {
		t.Fatalf("send media-only Message: %v", err)
	}
	if outbound.Body != "" ||
		len(outbound.Attachments) != 1 ||
		outbound.Attachments[0].ID != pending.ID ||
		outbound.Attachments[0].State != messaging.AttachmentStored {
		t.Fatalf("media-only Message = %#v", outbound)
	}
	replayed, status, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		Destination:    "+17275550119",
		AttachmentID:   pending.ID,
		IdempotencyKey: "attachment-message-1",
	})
	if err != nil ||
		status != messaging.MessageDuplicate ||
		replayed.ID != outbound.ID {
		t.Fatalf("attachment Message replay = %#v, %q, %v", replayed, status, err)
	}
	if _, _, err := module.Send(context.Background(), messaging.SendCommand{
		Identity:       identity,
		PracticeID:     authorization.Practice.ID,
		LocationID:     authorization.Locations[0].ID,
		Destination:    "+17275550119",
		AttachmentID:   pending.ID,
		IdempotencyKey: "attachment-message-reuse",
	}); !errors.Is(err, messaging.ErrConflict) {
		t.Fatalf("reused attachment error = %v", err)
	}
	if processed, err := moduleWorker.ProcessNextCommand(context.Background()); err != nil ||
		!processed {
		t.Fatalf("send outbound MMS = %t, %v", processed, err)
	}
	if len(provider.commands) != 1 || provider.commands[0].MediaURL == "" {
		t.Fatalf("outbound MMS command = %#v", provider.commands)
	}
	signedURL, err := url.Parse(provider.commands[0].MediaURL)
	if err != nil {
		t.Fatalf("parse provider media URL: %v", err)
	}
	providerContent, err := moduleProvider.OpenProviderAttachment(
		context.Background(),
		pending.ID,
		signedURL.Query().Get("expires"),
		signedURL.Query().Get("signature"),
	)
	if err != nil || !bytes.Equal(providerContent.Content, png) {
		t.Fatalf("open short-lived provider media = %#v, %v", providerContent, err)
	}
	authorizedContent, err := module.OpenAttachment(
		context.Background(),
		identity,
		pending.ID,
	)
	if err != nil || !bytes.Equal(authorizedContent.Content, png) {
		t.Fatalf("open authorized attachment = %#v, %v", authorizedContent, err)
	}

	now = now.Add(10 * time.Second)
	rawFailed := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.finalized","id":"attachment-outbound-failed","occurred_at":"%s","payload":{"id":"provider-message-1","from":{"phone_number":"+17275550110"},"to":[{"phone_number":"+17275550119","status":"delivery_failed"}]}}}`,
		now.Format(time.RFC3339),
	))
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	signature := base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), rawFailed...),
	))
	if _, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		provider.commands[0].CallbackToken,
		rawFailed,
		timestamp,
		signature,
	); err != nil {
		t.Fatalf("receive outbound MMS failure: %v", err)
	}
	if processed, err := moduleWorker.ProcessNextReceipt(context.Background()); err != nil ||
		!processed {
		t.Fatalf("project outbound MMS failure = %t, %v", processed, err)
	}
	type sendAgainResult struct {
		message messaging.Message
		status  messaging.MessageCreateStatus
		err     error
	}
	startConcurrentRetry := make(chan struct{})
	retryResults := make(chan sendAgainResult, 2)
	for range 2 {
		go func() {
			<-startConcurrentRetry
			message, status, err := module.SendAgain(
				context.Background(),
				messaging.SendAgainCommand{
					Identity:       identity,
					MessageID:      outbound.ID,
					IdempotencyKey: "attachment-message-new-attempt",
				},
			)
			retryResults <- sendAgainResult{
				message: message,
				status:  status,
				err:     err,
			}
		}()
	}
	close(startConcurrentRetry)
	firstRetry := <-retryResults
	secondRetry := <-retryResults
	if firstRetry.err != nil || secondRetry.err != nil ||
		firstRetry.message.ID != secondRetry.message.ID {
		t.Fatalf(
			"concurrent MMS retries = (%q, %q, %v) and (%q, %q, %v)",
			firstRetry.message.ID,
			firstRetry.status,
			firstRetry.err,
			secondRetry.message.ID,
			secondRetry.status,
			secondRetry.err,
		)
	}
	statuses := map[messaging.MessageCreateStatus]int{
		firstRetry.status:  1,
		secondRetry.status: 1,
	}
	if firstRetry.status == secondRetry.status {
		statuses[firstRetry.status] = 2
	}
	if statuses[messaging.MessageCreated] != 1 ||
		statuses[messaging.MessageDuplicate] != 1 {
		t.Fatalf("concurrent MMS retry statuses = %#v", statuses)
	}
	newAttempt := firstRetry.message
	if newAttempt.RetryOfMessageID != outbound.ID ||
		len(newAttempt.Attachments) != 1 ||
		newAttempt.Attachments[0].ID == pending.ID {
		t.Fatalf("outbound MMS new attempt = %#v", newAttempt)
	}
	var retryAttachmentCount int
	if err := pool.QueryRow(context.Background(), `
		SELECT count(*)
		FROM messaging_attachments
		WHERE message_id = $1
	`, newAttempt.ID).Scan(&retryAttachmentCount); err != nil {
		t.Fatalf("count concurrent MMS retry attachments: %v", err)
	}
	if retryAttachmentCount != 1 {
		t.Fatalf("concurrent MMS retry attachment count = %d, want 1", retryAttachmentCount)
	}
	newAttemptContent, err := module.OpenAttachment(
		context.Background(),
		identity,
		newAttempt.Attachments[0].ID,
	)
	if err != nil || !bytes.Equal(newAttemptContent.Content, png) {
		t.Fatalf("open retried outbound MMS = %#v, %v", newAttemptContent, err)
	}
	provider.sendResult = messaging.ProviderResult{MessageID: "provider-message-2"}
	if processed, err := moduleWorker.ProcessNextCommand(context.Background()); err != nil ||
		!processed {
		t.Fatalf("send outbound MMS new attempt = %t, %v", processed, err)
	}
	if len(provider.commands) != 2 || provider.commands[1].MediaURL == "" {
		t.Fatalf("outbound MMS new-attempt command = %#v", provider.commands)
	}

	now = now.Add(time.Minute)
	rawInbound := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.received","id":"attachment-inbound-event","occurred_at":"%s","payload":{"id":"attachment-inbound-provider-id","from":{"phone_number":"+17275550119"},"to":[{"phone_number":"+17275550110"}],"text":"Please review.","media":[{"url":%q,"content_type":"application/pdf"}]}}}`,
		now.Format(time.RFC3339),
		mediaServer.URL,
	))
	timestamp = fmt.Sprintf("%d", time.Now().Unix())
	signature = base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), rawInbound...),
	))
	if _, err := moduleProvider.ReceiveWebhook(
		context.Background(),
		"",
		rawInbound,
		timestamp,
		signature,
	); err != nil {
		t.Fatalf("receive inbound MMS: %v", err)
	}
	if processed, err := moduleWorker.ProcessNextReceipt(context.Background()); err != nil ||
		!processed {
		t.Fatalf("project inbound MMS = %t, %v", processed, err)
	}
	messages := phoneTimelineMessages(t, reads, identity, authorization.Practice.ID, outbound.Thread.ExternalPhone)
	inbound := messages[len(messages)-1]
	if len(inbound.Attachments) != 1 ||
		inbound.Attachments[0].State != messaging.AttachmentProcessing {
		t.Fatalf("processing inbound attachment = %#v", inbound)
	}
	attachmentID := inbound.Attachments[0].ID
	if processed, err := moduleWorker.ProcessNextAttachment(context.Background()); err != nil ||
		!processed {
		t.Fatalf("fail expired inbound media copy = %t, %v", processed, err)
	}
	messages = phoneTimelineMessages(t, reads, identity, authorization.Practice.ID, outbound.Thread.ExternalPhone)
	if latest := messages[len(messages)-1]; len(latest.Attachments) != 1 ||
		latest.Attachments[0].State != messaging.AttachmentUnavailable {
		t.Fatalf("unavailable inbound attachment = %#v", latest)
	}
	retrying, err := module.RetryAttachment(
		context.Background(),
		messaging.RetryAttachmentCommand{
			Identity:     identity,
			AttachmentID: attachmentID,
		},
	)
	if err != nil || retrying.State != messaging.AttachmentProcessing {
		t.Fatalf("retry inbound attachment = %#v, %v", retrying, err)
	}
	mediaAvailable = true
	if processed, err := moduleWorker.ProcessNextAttachment(context.Background()); err != nil ||
		!processed {
		t.Fatalf("copy inbound media = %t, %v", processed, err)
	}
	inboundContent, err := module.OpenAttachment(
		context.Background(),
		identity,
		attachmentID,
	)
	if err != nil ||
		inboundContent.Attachment.ID != attachmentID ||
		inboundContent.Attachment.State != messaging.AttachmentStored ||
		!bytes.Equal(inboundContent.Content, pdf) {
		t.Fatalf("stored inbound attachment = %#v, %v", inboundContent, err)
	}

	expiring, err := module.UploadAttachment(
		context.Background(),
		messaging.UploadAttachmentCommand{
			Identity:     identity,
			PracticeID:   authorization.Practice.ID,
			LocationID:   authorization.Locations[0].ID,
			FileName:     "expired.png",
			DeclaredType: "image/png",
			Content:      png,
		},
	)
	if err != nil {
		t.Fatalf("upload attachment for expiration: %v", err)
	}
	var expiringObjectKey string
	if err := pool.QueryRow(context.Background(), `SELECT object_key FROM messaging_attachments WHERE id=$1`, expiring.ID).Scan(&expiringObjectKey); err != nil {
		t.Fatal(err)
	}
	now = now.Add(16 * time.Minute)
	store.deleteError = errors.New("transient protected-object deletion failure")
	if err := moduleWorker.ExpirePendingAttachments(
		context.Background(),
	); err == nil {
		t.Fatal("attachment expiration ignored object deletion failure")
	}
	var expiredRowExists bool
	if err := pool.QueryRow(context.Background(), `
		SELECT EXISTS (
			SELECT 1
			FROM messaging_attachments
			WHERE id = $1
		)
	`, expiring.ID).Scan(&expiredRowExists); err != nil {
		t.Fatalf("inspect failed attachment expiration: %v", err)
	}
	if !expiredRowExists {
		t.Fatal("failed object deletion removed its retryable attachment row")
	}
	if _, err := memoryStore.Get(
		context.Background(),
		expiringObjectKey,
	); err != nil {
		t.Fatalf("failed expiration lost protected object: %v", err)
	}

	store.deleteError = nil
	now = now.Add(31 * time.Second)
	if err := moduleWorker.ExpirePendingAttachments(context.Background()); err != nil {
		t.Fatalf("retry attachment expiration: %v", err)
	}
	if err := pool.QueryRow(context.Background(), `
		SELECT EXISTS (
			SELECT 1
			FROM messaging_attachments
			WHERE id = $1
		)
	`, expiring.ID).Scan(&expiredRowExists); err != nil {
		t.Fatalf("inspect retried attachment expiration: %v", err)
	}
	if expiredRowExists {
		t.Fatal("successful object deletion retained expired attachment row")
	}
	if _, err := memoryStore.Get(
		context.Background(),
		expiringObjectKey,
	); !errors.Is(err, messaging.ErrObjectNotFound) {
		t.Fatalf("expired protected object error = %v, want not found", err)
	}
}

func TestPlatformOperatorMessagingWritesDirectlyAndAuditsAtomically(
	t *testing.T,
) {
	db := testdb.Open(t)
	pool := db.Owner
	now := time.Date(2026, time.July, 29, 14, 0, 0, 0, time.UTC)
	accessModule := access.New(db.As(testdb.Portal), func() time.Time { return now })
	operator := access.Identity{
		Subject:       "messaging-operator-subject",
		Email:         "messaging-operator@acuity.test",
		EmailVerified: true,
	}
	if _, err := access.New(pool, func() time.Time { return now }).Provision(context.Background(), access.Provisioning{
		Environment:       "test",
		RequestedBy:       "operator-messaging-test",
		PlatformOperators: []string{operator.Email},
		Practices: []access.PracticeProvision{{
			Key:       "support-message-a",
			Name:      "Support Message A",
			Locations: []access.LocationProvision{{Key: "office-a", Name: "Office A"}},
		}, {
			Key:       "support-message-b",
			Name:      "Support Message B",
			Locations: []access.LocationProvision{{Key: "office-b", Name: "Office B"}},
		}},
	}); err != nil {
		t.Fatalf("provision operator Messaging fixture: %v", err)
	}
	discovery, err := accessModule.DiscoverActor(context.Background(), operator)
	if err != nil || !discovery.PlatformOperator {
		t.Fatalf("discover Messaging Platform Operator = %#v, %v", discovery, err)
	}
	practices := make(map[string]access.PracticeAccess, len(discovery.Practices))
	for _, practice := range discovery.Practices {
		practices[practice.Practice.Name] = practice
	}
	practiceA := practices["Support Message A"]
	practiceB := practices["Support Message B"]
	if practiceA.Practice.ID == "" || practiceB.Practice.ID == "" {
		t.Fatalf("operator Messaging practices = %#v", discovery.Practices)
	}
	module := messaging.New(
		db.As(testdb.Portal),
		accessModule,
		work.New(db.As(testdb.Portal), accessModule, func() time.Time { return now }),
		&providerFixture{},
		messaging.Config{},
		func() time.Time { return now },
	)
	if err := messaging.New(
		pool,
		accessModule,
		work.New(pool, accessModule, func() time.Time { return now }),
		&providerFixture{},
		messaging.Config{},
		func() time.Time { return now },
	).Provision(context.Background(), []messaging.LocationProvision{{
		PracticeKey:        "support-message-a",
		LocationKey:        "office-a",
		Sender:             "+17275550120",
		MessagingProfileID: "support-profile-a",
	}, {
		PracticeKey:        "support-message-b",
		LocationKey:        "office-b",
		Sender:             "+17275550121",
		MessagingProfileID: "support-profile-b",
	}}); err != nil {
		t.Fatalf("provision operator Messaging senders: %v", err)
	}
	send := func(key string) error {
		_, _, err := module.Send(context.Background(), messaging.SendCommand{
			Identity:       operator,
			PracticeID:     practiceA.Practice.ID,
			LocationID:     practiceA.Locations[0].ID,
			Destination:    "+17275550199",
			Body:           "Operator office message.",
			IdempotencyKey: key,
		})
		return err
	}
	if _, err := pool.Exec(context.Background(), `
		ALTER TABLE access_audit_events
		ADD CONSTRAINT reject_message_sent_audit
		CHECK (action <> 'message.sent')
	`); err != nil {
		t.Fatalf("install Message audit failure fixture: %v", err)
	}
	if err := send("operator-message-audit-failure"); err == nil {
		t.Fatal("Message succeeded while its required operator audit failed")
	}
	var rolledBackThreads, rolledBackMessages, rolledBackCommands, messageAudits int
	if err := pool.QueryRow(context.Background(), `
		SELECT
			(SELECT count(*) FROM messaging_threads),
			(SELECT count(*) FROM messaging_messages),
			(SELECT count(*) FROM messaging_provider_commands),
			(
				SELECT count(*)
				FROM access_audit_events
				WHERE action = 'message.sent'
			)
	`).Scan(
		&rolledBackThreads,
		&rolledBackMessages,
		&rolledBackCommands,
		&messageAudits,
	); err != nil {
		t.Fatalf("inspect Message audit rollback: %v", err)
	}
	if rolledBackThreads != 0 ||
		rolledBackMessages != 0 ||
		rolledBackCommands != 0 ||
		messageAudits != 0 {
		t.Fatalf(
			"failed Message audit was not atomic: %d/%d/%d rows, %d audits",
			rolledBackThreads,
			rolledBackMessages,
			rolledBackCommands,
			messageAudits,
		)
	}
	if _, err := pool.Exec(context.Background(), `
		ALTER TABLE access_audit_events
		DROP CONSTRAINT reject_message_sent_audit
	`); err != nil {
		t.Fatalf("remove Message audit failure fixture: %v", err)
	}
	if err := send("operator-message-success"); err != nil {
		t.Fatalf("send operator Message: %v", err)
	}
	var auditSubject string
	if err := pool.QueryRow(context.Background(), `
		SELECT actor_subject
		FROM access_audit_events
		WHERE action = 'message.sent'
	`).Scan(&auditSubject); err != nil {
		t.Fatalf("read operator Message audit: %v", err)
	}
	if auditSubject != operator.Subject {
		t.Fatalf("operator Message audit subject = %q", auditSubject)
	}
	if _, status, err := module.Send(
		context.Background(),
		messaging.SendCommand{
			Identity:       operator,
			PracticeID:     practiceB.Practice.ID,
			LocationID:     practiceB.Locations[0].ID,
			Destination:    "+17275550199",
			Body:           "Same actor and key in a different Practice.",
			IdempotencyKey: "operator-message-success",
		},
	); err != nil || status != messaging.MessageCreated {
		t.Fatalf(
			"Practice-scoped Message idempotency = %q, %v",
			status,
			err,
		)
	}
}

type providerFixture struct {
	commands        []messaging.ProviderCommand
	sendResult      messaging.ProviderResult
	sendError       error
	reconcileResult messaging.ProviderResult
	reconcileError  error
}

func (fixture *providerFixture) Send(
	_ context.Context,
	command messaging.ProviderCommand,
) (messaging.ProviderResult, error) {
	fixture.commands = append(fixture.commands, command)
	if fixture.sendError != nil {
		err := fixture.sendError
		fixture.sendError = nil
		result := fixture.sendResult
		fixture.sendResult = messaging.ProviderResult{}
		return result, err
	}
	if fixture.sendResult.MessageID != "" {
		result := fixture.sendResult
		fixture.sendResult = messaging.ProviderResult{}
		return result, nil
	}
	return messaging.ProviderResult{
		MessageID: "provider-message-1",
	}, nil
}

func (fixture *providerFixture) Reconcile(
	_ context.Context,
	providerMessageID string,
) (messaging.ProviderResult, error) {
	if fixture.reconcileError != nil {
		return messaging.ProviderResult{}, fixture.reconcileError
	}
	if fixture.reconcileResult.MessageID != providerMessageID {
		return messaging.ProviderResult{}, messaging.ErrAmbiguous
	}
	return fixture.reconcileResult, nil
}

type deleteFailingAttachmentStore struct {
	messaging.AttachmentObjectStore
	deleteError error
}

func (store *deleteFailingAttachmentStore) Delete(
	ctx context.Context,
	key string,
) error {
	if store.deleteError != nil {
		return store.deleteError
	}
	return store.AttachmentObjectStore.Delete(ctx, key)
}

func TestRecategorizedMessageFollowUpStillDeduplicatesItsThread(t *testing.T) {
	f := newAutomaticAcknowledgementTestFixture(t, false)
	ctx := context.Background()
	var threadID string
	if err := f.pool.QueryRow(ctx, `INSERT INTO messaging_threads(practice_id,location_id,office_phone,external_phone) VALUES($1,$2,'+15550000000','+15550100001') RETURNING id::text`, f.practiceID, f.locationID).Scan(&threadID); err != nil {
		t.Fatal(err)
	}
	inbound := func(body string) string {
		t.Helper()
		var messageID string
		if err := f.pool.QueryRow(ctx, `INSERT INTO messaging_messages(thread_id,practice_id,location_id,direction,body,sender,destination,delivery_state,created_at,updated_at) VALUES($1,$2,$3,'INBOUND',$4,'+15550100001','+15550000000','DELIVERED',$5,$5) RETURNING id::text`, threadID, f.practiceID, f.locationID, body, f.now).Scan(&messageID); err != nil {
			t.Fatal(err)
		}
		return messageID
	}
	first, _, err := f.module.CreateFollowUpTask(ctx, messaging.CreateFollowUpTaskCommand{Identity: f.identity, MessageID: inbound("Synthetic first request")})
	if err != nil {
		t.Fatal(err)
	}
	clock := func() time.Time { return *f.clock }
	if _, err := work.New(f.db.As(testdb.Portal), access.New(f.db.As(testdb.Portal), clock), clock).ChangeTaskCategory(ctx, work.ChangeTaskCategoryCommand{Identity: f.identity, TaskID: first.ID, ExpectedVersion: first.Version, Category: work.TaskCategoryMedication}); err != nil {
		t.Fatal(err)
	}
	second, status, err := f.module.CreateFollowUpTask(ctx, messaging.CreateFollowUpTaskCommand{Identity: f.identity, MessageID: inbound("Synthetic second request")})
	if err != nil || status != work.TaskDuplicate || second.ID != first.ID {
		t.Fatalf("second follow-up = %q, %q, %v; want duplicate of %q", second.ID, status, err, first.ID)
	}
}
