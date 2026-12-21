package observability_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/observability"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLoggerBoundsLabelsAndExcludesIdentifiers(t *testing.T) {
	var output bytes.Buffer
	observer := observability.NewLogger(
		observability.RuntimeRole("patient@example.test"),
		"patient@example.test",
		slog.New(slog.NewJSONHandler(&output, nil)),
	)

	observer.Observe(observability.ProviderCommandCompleted(
		observability.CommandAction("+15555550100"),
		observability.CommandOutcome("call-123"),
		2*time.Second,
		500*time.Millisecond,
	))
	observer.Observe(observability.BackendRequest(
		observability.AvailabilityRoute("/v1/patients/patient-123"),
		observability.AvailabilityOutcome("patient@example.test"),
		observability.FailureStage("+15555550100"),
		20*time.Millisecond,
	))

	for _, forbidden := range []string{
		"patient-123",
		"patient@example.test",
		"+15555550100",
		"call-123",
	} {
		if strings.Contains(output.String(), forbidden) {
			t.Fatalf("metrics contain unbounded value %q: %s", forbidden, output.String())
		}
	}
	entry := findMetric(t, entries(t, output.String()),
		"acuity_call_center_provider_command")
	if entry["runtime_role"] != "other" ||
		entry["revision"] != "unknown" ||
		entry["action"] != "other" ||
		entry["outcome"] != "other" {
		t.Fatalf("bounded provider metric = %#v", entry)
	}
	availability := findMetric(t, entries(t, output.String()), "acuity_backend_availability")
	if availability["route"] != "other" ||
		availability["outcome"] != "other" ||
		availability["failure_stage"] != "other" {
		t.Fatalf("bounded availability metric = %#v", availability)
	}
}

func TestLoggerEmitsFixedConvergenceCapacityAndCoordinationContract(t *testing.T) {
	var output bytes.Buffer
	observer := observability.NewLogger(
		observability.RuntimeWorker,
		"worker-00018-a1b",
		slog.New(slog.NewJSONHandler(&output, nil)),
	)

	observer.Observe(observability.WebhookAcknowledged(
		observability.WebhookDuplicate, 18*time.Millisecond))
	observer.Observe(observability.InboundTextDropped(observability.InboundTextUnmatched))
	observer.Observe(observability.ReceiptQueue(12, 7*time.Second, 4, 3, 1))
	observer.Observe(observability.TerminalCleanup(2, 90*time.Second, 3, 2*time.Minute))
	observer.Observe(observability.ReceiptProcessed(
		observability.ReceiptObsolete, 7*time.Second, 80*time.Millisecond))
	observer.Observe(observability.DatabasePoolState(4, 1, 4))
	observer.Observe(observability.DatabaseExecuted(
		observability.DatabaseCause("deadlock"),
		12*time.Millisecond,
	))
	observer.Observe(observability.SSEStreamOpened())
	observer.Observe(observability.SSEStreamClosed(observability.SSEClientClosed))
	observer.Observe(observability.SSEListenerConnected(true))
	observer.Observe(observability.StaffAnswered(observability.StaffAnswerLostRace))
	observer.Observe(observability.CallLegBridged(1250 * time.Millisecond))
	observer.Observe(observability.VoicemailPlayback(
		observability.RecordingPlaybackRateLimited,
		250*time.Millisecond,
	))
	observer.Observe(observability.CallRecordingPlayback(
		observability.RecordingPlaybackSucceeded,
		300*time.Millisecond,
	))
	observer.Observe(observability.RecordingMaintenance(
		observability.RecordingReconciliation,
		observability.RecordingMaintenanceExhausted,
		10,
	))
	observer.Observe(observability.RecordingQueue(
		4,
		3*time.Minute,
		2,
		7,
		26*time.Hour,
		3,
		1,
	))

	logs := entries(t, output.String())
	assertField(t, logs, "acuity_call_center_webhook_acknowledgement",
		"seconds", 0.018)
	assertField(t, logs, "acuity_call_center_inbound_text_drop", "reason", "unmatched")
	assertField(t, logs, "acuity_call_center_receipt_queue", "depth", float64(12))
	assertField(t, logs, "acuity_call_center_receipt_queue",
		"quarantined_depth", float64(1))
	assertField(t, logs, "acuity_call_center_receipt_queue",
		"projection_retry_depth", float64(4))
	assertField(t, logs, "acuity_call_center_receipt_queue",
		"related_fact_depth", float64(3))
	assertField(t, logs, "acuity_call_center_terminal_cleanup",
		"staff_occupancy", float64(2))
	assertField(t, logs, "acuity_call_center_terminal_cleanup",
		"unresolved_hangups", float64(3))
	assertField(t, logs, "acuity_call_center_receipt_processing",
		"outcome", "obsolete")
	assertField(t, logs, "acuity_call_center_database_pool",
		"saturation_ratio", float64(1))
	assertField(t, logs, "acuity_backend_database_execution",
		"cause", "deadlock")
	assertField(t, logs, "acuity_call_center_sse_stream", "active", float64(0))
	assertField(t, logs, "acuity_call_center_sse_listener",
		"state", "connected")
	assertField(t, logs, "acuity_call_center_staff_answer",
		"outcome", "lost_race")
	assertField(t, logs, "acuity_call_center_answer_to_bridge",
		"seconds", 1.25)
	assertField(t, logs, "acuity_call_center_voicemail_playback",
		"outcome", "rate_limited")
	assertField(t, logs, "acuity_call_center_call_recording_playback",
		"outcome", "succeeded")
	assertField(t, logs, "acuity_call_center_recording_maintenance",
		"operation", "reconciliation")
	assertField(t, logs, "acuity_call_center_recording_maintenance",
		"outcome", "exhausted")
	assertField(t, logs, "acuity_call_center_recording_maintenance",
		"attempt", float64(10))
	assertField(t, logs, "acuity_call_center_recording_queue",
		"reconciliation_depth", float64(4))
	assertField(t, logs, "acuity_call_center_recording_queue",
		"oldest_reconciliation_age_seconds", float64(180))
	assertField(t, logs, "acuity_call_center_recording_queue",
		"reconciliation_retry_depth", float64(2))
	assertField(t, logs, "acuity_call_center_recording_queue",
		"retention_depth", float64(7))
	assertField(t, logs, "acuity_call_center_recording_queue",
		"oldest_retention_age_seconds", float64(93600))
	assertField(t, logs, "acuity_call_center_recording_queue",
		"retention_retry_depth", float64(3))
	assertField(t, logs, "acuity_call_center_recording_queue",
		"unavailable_depth", float64(1))
}

func TestCallingChangeReportLogsBoundedDiscovery(t *testing.T) {
	var output bytes.Buffer
	observer := observability.NewLogger(
		observability.RuntimePortalAPI,
		"portal-api-00042-abc",
		slog.New(slog.NewJSONHandler(&output, nil)),
	)

	observability.Record(observer, observability.CallingChangeReported(""))
	if output.Len() != 0 {
		t.Fatalf("empty change report logged: %s", output.String())
	}
	observability.Record(observer, observability.CallingChangeReported(
		"discovery=missed;hints=covered;tab=hidden;offer=ringing",
	))
	missed := findMetric(t, entries(t, output.String()), "acuity_call_center_calling_change")
	if missed["discovery"] != "missed" || missed["hints"] != "covered" ||
		missed["tab"] != "hidden" || missed["offer"] != "ringing" {
		t.Fatalf("missed change metric = %#v", missed)
	}

	output.Reset()
	observability.Record(observer, observability.CallingChangeReported(
		"discovery=call-123;hints=leg-456;offer",
	))
	if strings.Contains(output.String(), "call-123") ||
		strings.Contains(output.String(), "leg-456") {
		t.Fatalf("change metric echoed client input: %s", output.String())
	}
	bounded := findMetric(t, entries(t, output.String()), "acuity_call_center_calling_change")
	if bounded["discovery"] != "other" || bounded["hints"] != "other" ||
		bounded["tab"] != "other" || bounded["offer"] != "other" {
		t.Fatalf("bounded change metric = %#v", bounded)
	}
}

func TestSoftphoneMediaReportLogsOnlyABoundedReason(t *testing.T) {
	var output bytes.Buffer
	observer := observability.NewLogger(
		observability.RuntimePortalAPI,
		"portal-api-00042-abc",
		slog.New(slog.NewJSONHandler(&output, nil)),
	)

	for _, empty := range []string{"", "reason=", "no_inbound_audio"} {
		observability.Record(observer, observability.SoftphoneMediaReported(empty))
	}
	if output.Len() != 0 {
		t.Fatalf("malformed media report logged: %s", output.String())
	}
	observability.Record(observer, observability.SoftphoneMediaReported("reason=no_inbound_audio"))
	oneWay := findMetric(t, entries(t, output.String()), "acuity_call_center_softphone_media")
	if oneWay["reason"] != "no_inbound_audio" {
		t.Fatalf("media metric = %#v", oneWay)
	}

	output.Reset()
	observability.Record(observer, observability.SoftphoneMediaReported("reason=call-123"))
	if strings.Contains(output.String(), "call-123") {
		t.Fatalf("media metric echoed client input: %s", output.String())
	}
	if bounded := findMetric(t, entries(t, output.String()), "acuity_call_center_softphone_media"); bounded["reason"] != "other" {
		t.Fatalf("bounded media metric = %#v", bounded)
	}
}

func TestCallLegHangupLogsBoundedProviderCause(t *testing.T) {
	var output bytes.Buffer
	observer := observability.NewLogger(
		observability.RuntimeWorker,
		"worker-00018-a1b",
		slog.New(slog.NewJSONHandler(&output, nil)),
	)

	observability.Record(observer, observability.CallLegHungUp("STAFF", true, "normal_clearing"))
	ended := findMetric(t, entries(t, output.String()), "acuity_call_center_call_leg_hangup")
	if ended["role"] != "staff" || ended["bridged"] != true ||
		ended["cause"] != "normal_clearing" {
		t.Fatalf("hangup metric = %#v", ended)
	}

	output.Reset()
	observability.Record(observer, observability.CallLegHungUp("leg-456", false, "sip:+15550100"))
	if strings.Contains(output.String(), "leg-456") || strings.Contains(output.String(), "5550100") {
		t.Fatalf("hangup metric echoed provider input: %s", output.String())
	}
	bounded := findMetric(t, entries(t, output.String()), "acuity_call_center_call_leg_hangup")
	if bounded["role"] != "other" || bounded["bridged"] != false ||
		bounded["cause"] != "other" {
		t.Fatalf("bounded hangup metric = %#v", bounded)
	}
}

func TestLoggerOmitsSuccessfulDatabaseWorkAndPreservesFailuresAndCapacity(t *testing.T) {
	var output bytes.Buffer
	observer := observability.NewLogger(
		observability.RuntimeWorker,
		"worker-00018-a1b",
		slog.New(slog.NewJSONHandler(&output, nil)),
	)

	observability.Record(observer, observability.DatabasePoolAcquired(
		observability.PoolAcquireSucceeded,
		2*time.Millisecond,
	))
	observability.Record(observer, observability.DatabaseExecuted(
		observability.DatabaseSucceeded,
		3*time.Millisecond,
	))
	if output.Len() != 0 {
		t.Fatalf("successful database work emitted logs: %s", output.String())
	}

	observability.Record(observer, observability.DatabasePoolAcquired(
		observability.PoolAcquireTimeout,
		1500*time.Millisecond,
	))
	observability.Record(observer, observability.DatabaseExecuted(
		observability.DatabaseCause("statement_timeout"),
		5*time.Second,
	))
	observability.Record(observer, observability.DatabasePoolState(2, 0, 2))

	logs := entries(t, output.String())
	if len(logs) != 3 {
		t.Fatalf("retained database observations = %d, want 3: %#v", len(logs), logs)
	}
	assertField(t, logs, "acuity_call_center_database_pool_acquire",
		"outcome", "timeout")
	assertField(t, logs, "acuity_backend_database_execution",
		"cause", "statement_timeout")
	assertField(t, logs, "acuity_call_center_database_pool",
		"saturation_ratio", float64(1))
}

func entries(t *testing.T, output string) []map[string]any {
	t.Helper()
	var result []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("decode metric log: %v", err)
		}
		result = append(result, entry)
	}
	return result
}

func findMetric(t *testing.T, logs []map[string]any, name string) map[string]any {
	t.Helper()
	for index := len(logs) - 1; index >= 0; index-- {
		if logs[index]["metric"] == name {
			return logs[index]
		}
	}
	t.Fatalf("metric %q not found in %#v", name, logs)
	return nil
}

func assertField(
	t *testing.T,
	logs []map[string]any,
	metric string,
	field string,
	want any,
) {
	t.Helper()
	if got := findMetric(t, logs, metric)[field]; got != want {
		t.Fatalf("%s %s = %#v, want %#v", metric, field, got, want)
	}
}

func TestPoolTracerSeparatesPoolBudgetTimeoutFromOperationDeadlinesAndCancellation(t *testing.T) {
	for _, test := range []struct {
		name    string
		context func(t *testing.T) context.Context
		want    string
	}{
		{name: "expired operation", want: "operation_timeout", context: func(t *testing.T) context.Context {
			parent, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
			t.Cleanup(cancel)
			return parent
		}},
		{name: "canceled", want: "canceled", context: func(*testing.T) context.Context {
			parent, cancel := context.WithCancel(context.Background())
			cancel()
			return parent
		}},
		{name: "pool budget", want: "timeout", context: func(t *testing.T) context.Context {
			parent, cancelParent := context.WithTimeout(context.Background(), time.Second)
			t.Cleanup(cancelParent)
			budget, cancelBudget := context.WithTimeoutCause(parent, time.Millisecond, observability.PoolAcquireTimeoutCause)
			t.Cleanup(cancelBudget)
			<-budget.Done()
			return budget
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			observer := observability.NewLogger(observability.RuntimeWorker, "worker-test", slog.New(slog.NewJSONHandler(&output, nil)))
			tracer := observability.NewPoolTracer(observer)
			ctx := tracer.TraceAcquireStart(test.context(t), nil, pgxpool.TraceAcquireStartData{})
			tracer.TraceAcquireEnd(ctx, nil, pgxpool.TraceAcquireEndData{Err: ctx.Err()})
			entry := findMetric(t, entries(t, output.String()), "acuity_call_center_database_pool_acquire")
			if entry["outcome"] != test.want {
				t.Fatalf("pool acquisition metric = %#v", entry)
			}
		})
	}
}
