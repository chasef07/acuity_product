package humancalling_test

import (
	"context"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/humancalling"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
)

func TestCommandFailureAfterCallerHangupDuringGreetingKeepsMissedCall(t *testing.T) {
	call := admitInboundCall(t, "greeting-hangup")
	call.answerAndRing(t)
	call.completeRingWindow(t)
	call.failCommandAfterCallerHangup(t, humancalling.CommandSpeakVoicemail)

	read := call.read(t)
	if call.terminalOutcome(t) != "MISSED" || read.State != humancalling.CallMissed ||
		read.Voicemail.TaskID == "" || call.callerHangups() != 0 {
		t.Fatalf("Speak failure after caller hangup = outcome:%s state:%s task:%q caller hangups:%d",
			call.terminalOutcome(t), read.State, read.Voicemail.TaskID, call.callerHangups())
	}
}

type inboundCall struct {
	db       *testdb.DB
	portal   *humancalling.Module
	worker   *humancalling.Module
	provider *recordingProvider
	caller   humancalling.ProviderFact
	staff    access.Identity
	now      time.Time
}

func admitInboundCall(t *testing.T, prefix string) inboundCall {
	t.Helper()
	now := time.Date(2026, time.October, 21, 15, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	db := testdb.Open(t)
	portalAccess := access.New(db.As(testdb.Portal), clock)
	authorization, staff := provisionConcurrentStaff(t, db.Owner, portalAccess, now, prefix, 1)
	provider := &recordingProvider{dialResults: []humancalling.ProviderResult{{
		CallControlID: prefix + "-staff-control", CallLegID: prefix + "-staff-leg",
	}}}
	config := humancalling.Config{
		HandoffSIPDomain: "synthetic.sip.telnyx.com", StaffSIPDomain: "sip.telnyx.com",
		RingWindowDuration: 20 * time.Second, HandoffTokenKey: []byte("0123456789abcdef0123456789abcdef"),
		CallControlID: "staff-call-control-connection", CredentialConnectionID: "staff-credential-connection",
		FromNumber: "+14843336938", RingbackURL: "https://media.synthetic.test/ringback.wav",
	}
	portal := humancalling.New(db.As(testdb.Portal), portalAccess, provider, config, clock)
	worker := humancalling.New(db.As(testdb.Worker), access.New(db.As(testdb.Worker), clock), provider, config, clock)
	prepareCredentials(t, worker)
	readyConcurrentStaff(t, portal, staff, prefix+"-browser")
	if _, err := portal.CreateHandoff(context.Background(), humancalling.CreateHandoffCommand{
		Service:    humancalling.ServiceIdentity{Subject: "abita-" + prefix, PracticeID: authorization.Practice.ID},
		LocationID: authorization.Locations[0].ID, SourceCallID: prefix + "-source",
		IdempotencyKey: prefix + "-handoff", Contact: humancalling.ContactContext{Phone: "+15555550100"},
	}); err != nil {
		t.Fatal(err)
	}
	call := inboundCall{
		db: db, portal: portal, worker: worker, provider: provider, staff: staff[0], now: now,
		caller: humancalling.ProviderFact{
			EventID: prefix + "-caller-initiated", Type: humancalling.FactCallInitiated,
			OccurredAt: now, ConnectionID: "staff-call-control-connection",
			CallControlID: prefix + "-caller-control", CallLegID: prefix + "-caller-leg",
			CallSessionID: prefix + "-caller-session", From: "+15555550100", To: "+14843989071",
		},
	}
	call.apply(t, call.caller)
	return call
}

func (call inboundCall) apply(t *testing.T, fact humancalling.ProviderFact) {
	t.Helper()
	if fact.CallControlID == "" {
		fact.CallControlID = call.caller.CallControlID
		fact.CallLegID = call.caller.CallLegID
		fact.CallSessionID = call.caller.CallSessionID
	}
	if err := call.worker.ApplyProviderFact(context.Background(), fact); err != nil {
		t.Fatalf("apply %s: %v", fact.EventID, err)
	}
}

func (call inboundCall) answerAndRing(t *testing.T) {
	t.Helper()
	processAllCommands(t, call.worker)
	answered := call.caller
	answered.EventID = call.caller.EventID + "-answered"
	answered.Type = humancalling.FactCallAnswered
	answered.OccurredAt = call.now.Add(time.Second)
	call.apply(t, answered)
	processAllCommands(t, call.worker)
}

func (call inboundCall) completeRingWindow(t *testing.T) {
	t.Helper()
	call.apply(t, humancalling.ProviderFact{
		EventID: call.caller.EventID + "-ring-completed", Type: humancalling.FactPlaybackEnded,
		OccurredAt: call.now.Add(20 * time.Second), PlaybackStatus: "completed",
		ClientState: call.clientState(humancalling.CommandStartRingWindow),
	})
}

func (call inboundCall) completeGreeting(t *testing.T) {
	t.Helper()
	processAllCommands(t, call.worker)
	call.apply(t, humancalling.ProviderFact{
		EventID: call.caller.EventID + "-greeting-completed", Type: humancalling.FactSpeakEnded,
		OccurredAt: call.now.Add(30 * time.Second), PlaybackStatus: "completed",
		ClientState: call.clientState(humancalling.CommandSpeakVoicemail),
	})
}

func (call inboundCall) failCommandAfterCallerHangup(t *testing.T, action humancalling.CommandAction) {
	t.Helper()
	call.provider.mu.Lock()
	call.provider.blockAction = action
	call.provider.blockStarted = make(chan struct{})
	call.provider.blockRelease = make(chan struct{})
	call.provider.blockError = humancalling.ErrProviderTargetAbsent
	started, release := call.provider.blockStarted, call.provider.blockRelease
	call.provider.mu.Unlock()
	processed := make(chan error, 1)
	go func() {
		for {
			ok, err := call.worker.ProcessNextCommand(context.Background())
			if err != nil || !ok {
				processed <- err
				return
			}
		}
	}()
	select {
	case <-started:
	case err := <-processed:
		t.Fatalf("%s was never sent: %v", action, err)
	}
	hangupErr := call.worker.ApplyProviderFact(context.Background(), humancalling.ProviderFact{
		EventID: call.caller.EventID + "-hangup", Type: humancalling.FactCallHangup,
		OccurredAt: call.now.Add(25 * time.Second), CallControlID: call.caller.CallControlID,
		CallLegID: call.caller.CallLegID, CallSessionID: call.caller.CallSessionID,
		HangupCause: "normal_clearing",
	})
	close(release)
	if err := <-processed; err != nil {
		t.Fatalf("finish %s: %v", action, err)
	}
	if hangupErr != nil {
		t.Fatalf("apply caller hangup: %v", hangupErr)
	}
}

func (call inboundCall) clientState(action humancalling.CommandAction) string {
	state, _ := call.provider.last(action).Payload["client_state"].(string)
	return state
}

func (call inboundCall) callerHangups() int {
	hangups := 0
	for _, command := range call.provider.all(humancalling.CommandHangupLeg) {
		if command.TargetID == call.caller.CallControlID {
			hangups++
		}
	}
	return hangups
}

func (call inboundCall) terminalOutcome(t *testing.T) string {
	t.Helper()
	var outcome string
	if err := call.db.Owner.QueryRow(context.Background(), `
		SELECT COALESCE(terminal_outcome, '') FROM human_calling_calls
	`).Scan(&outcome); err != nil {
		t.Fatal(err)
	}
	return outcome
}

func (call inboundCall) read(t *testing.T) humancalling.Call {
	t.Helper()
	var callID string
	if err := call.db.Owner.QueryRow(context.Background(), `
		SELECT id::text FROM human_calling_calls
	`).Scan(&callID); err != nil {
		t.Fatal(err)
	}
	read, err := call.portal.ReadCall(context.Background(), call.staff, callID)
	if err != nil {
		t.Fatalf("read Call: %v", err)
	}
	return read
}
