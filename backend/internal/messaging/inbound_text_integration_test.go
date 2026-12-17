package messaging_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/messaging"
	"github.com/chasef07/acuity_product/backend/internal/observability"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
	"github.com/chasef07/acuity_product/backend/internal/work"
	"github.com/chasef07/acuity_product/backend/internal/workspace"
)

type inboundTextFixture struct {
	automaticAcknowledgementTestFixture
	t      *testing.T
	reads  *workspace.Module
	access *access.Module
}

func newInboundTextFixture(t *testing.T) inboundTextFixture {
	base := newAutomaticAcknowledgementTestFixture(t, true)
	accessModule := access.New(base.db.As(testdb.Portal), func() time.Time { return *base.clock })
	return inboundTextFixture{base, t, workspace.New(base.db.As(testdb.Portal), accessModule), accessModule}
}

func (f inboundTextFixture) receive(id, from, to, text string, media []map[string]string) {
	f.t.Helper()
	raw, err := json.Marshal(map[string]any{"data": map[string]any{
		"record_type": "event", "event_type": "message.received", "id": id,
		"occurred_at": f.clock.Format(time.RFC3339),
		"payload": map[string]any{
			"id": "provider-" + id, "from": map[string]string{"phone_number": from},
			"to": []map[string]string{{"phone_number": to}}, "text": text, "media": media,
		},
	}})
	if err != nil {
		f.t.Fatal(err)
	}
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	signature := base64.StdEncoding.EncodeToString(ed25519.Sign(f.privateKey, append([]byte(timestamp+"|"), raw...)))
	if _, err := f.ingress.ReceiveWebhook(context.Background(), "", raw, timestamp, signature); err != nil {
		f.t.Fatalf("receive %s: %v", id, err)
	}
}

func (f inboundTextFixture) project(worker *messaging.Module) {
	f.t.Helper()
	if processed, err := worker.ProcessNextReceipt(context.Background()); err != nil || !processed {
		f.t.Fatalf("project text = %t, %v", processed, err)
	}
}

func (f inboundTextFixture) latest() messaging.Message {
	f.t.Helper()
	messages := phoneTimelineMessages(f.t, f.reads, f.identity, f.practiceID, f.task.Phone)
	if len(messages) == 0 {
		f.t.Fatal("staff see no text from the patient")
	}
	return messages[len(messages)-1]
}

func TestTextWithSeveralPicturesShowsEveryPictureAndAllOfItsWords(t *testing.T) {
	fixture := newInboundTextFixture(t)
	png := append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, bytes.Repeat([]byte{0}, 64)...)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/back" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(png)
	}))
	defer server.Close()
	worker := messaging.New(
		fixture.db.As(testdb.Worker), fixture.access, fixture.work, fixture.provider,
		messaging.Config{AttachmentStore: messaging.NewMemoryAttachmentStore(), HTTPClient: server.Client()},
		func() time.Time { return *fixture.clock },
	)
	words := strings.TrimSpace(strings.Repeat("My insurance changed. ", 120))
	fixture.receive("three-pictures", fixture.task.Phone, "+17275550100", words, []map[string]string{
		{"url": server.URL + "/front", "content_type": "image/png"},
		{"url": server.URL + "/back", "content_type": "image/png"},
		{"url": server.URL + "/prescription", "content_type": "image/png"},
	})
	fixture.project(worker)
	for range 3 {
		if processed, err := worker.ProcessNextAttachment(context.Background()); err != nil || !processed {
			t.Fatalf("copy picture = %t, %v", processed, err)
		}
	}

	message := fixture.latest()
	if message.Body != words {
		t.Fatalf("staff see %d characters of a %d character text", len(message.Body), len(words))
	}
	got := []string{}
	for _, attachment := range message.Attachments {
		if attachment.MessageID != message.ID {
			t.Fatalf("picture belongs to %q, want %q", attachment.MessageID, message.ID)
		}
		got = append(got, attachment.FileName+" "+string(attachment.State))
	}
	want := "attachment-1.png STORED, attachment-2.png UNAVAILABLE, attachment-3.png STORED"
	if strings.Join(got, ", ") != want {
		t.Fatalf("pictures = %s, want %s", strings.Join(got, ", "), want)
	}
}

func TestTextThatArrivesEmptyStillReachesStaff(t *testing.T) {
	fixture := newInboundTextFixture(t)
	fixture.receive("empty", fixture.task.Phone, "+17275550100", "", nil)
	fixture.project(fixture.worker)
	if message := fixture.latest(); message.Body != "" || len(message.Attachments) != 0 {
		t.Fatalf("empty text = %#v", message)
	}
	var reviews int
	if err := fixture.pool.QueryRow(context.Background(), `SELECT count(*) FROM work_tasks WHERE origin='INBOUND_MESSAGE_REVIEW' AND state='OPEN'`).Scan(&reviews); err != nil {
		t.Fatal(err)
	}
	if reviews != 1 {
		t.Fatalf("empty text opened %d reviews, want 1", reviews)
	}
}

func TestTextStaffCannotSeeIsReported(t *testing.T) {
	for _, test := range []struct{ name, from, to, reason string }{
		{"unusable sender", "72975", "+17275550100", "invalid"},
		{"number with no office", "+17275550199", "+17275550177", "unmatched"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newInboundTextFixture(t)
			var output bytes.Buffer
			worker := messaging.New(
				fixture.db.As(testdb.Worker), fixture.access, fixture.work, fixture.provider,
				messaging.Config{Observer: observability.NewLogger(
					observability.RuntimeWorker, "worker-1", slog.New(slog.NewJSONHandler(&output, nil)),
				)},
				func() time.Time { return *fixture.clock },
			)
			fixture.receive("dropped", test.from, test.to, "Hello", nil)
			fixture.project(worker)
			if !strings.Contains(output.String(), `"metric":"acuity_call_center_inbound_text_drop"`) ||
				!strings.Contains(output.String(), `"reason":"`+test.reason+`"`) {
				t.Fatalf("dropped text metrics = %s", output.String())
			}
		})
	}
}

func TestRecoveredTextKeepsItsTimeAndGetsAFullReviewWindow(t *testing.T) {
	fixture := newInboundTextFixture(t)
	sentAt := fixture.now
	fixture.receive("recovered", fixture.task.Phone, "+17275550100", "Here is my card", []map[string]string{
		{"url": "https://media.example.test/front.jpg", "content_type": "image/jpeg"},
		{"url": "https://media.example.test/back.jpg", "content_type": "image/jpeg"},
	})
	*fixture.clock = sentAt.Add(20 * 24 * time.Hour)
	fixture.project(fixture.worker)

	if message := fixture.latest(); !message.CreatedAt.Equal(sentAt) {
		t.Fatalf("recovered text shows %s, want the time it was sent %s", message.CreatedAt, sentAt)
	}
	sweeper := work.New(fixture.db.As(testdb.Worker), fixture.access, func() time.Time { return *fixture.clock })
	if closed, err := sweeper.ExpireTextReviews(context.Background()); err != nil || closed != 0 {
		t.Fatalf("expiry closed %d recovered reviews, %v; want staff to get their five days", closed, err)
	}
}
