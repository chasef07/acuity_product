package httpapi_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/api"
	"github.com/chasef07/acuity_product/backend/internal/httpapi"
	"github.com/chasef07/acuity_product/backend/internal/humancalling"
	"github.com/chasef07/acuity_product/backend/internal/interaction"
	"github.com/chasef07/acuity_product/backend/internal/messaging"
	"github.com/chasef07/acuity_product/backend/internal/testaccess"
	"github.com/chasef07/acuity_product/backend/internal/testdb"
	"github.com/chasef07/acuity_product/backend/internal/work"
	"github.com/chasef07/acuity_product/backend/internal/workspace"
	"github.com/google/uuid"
)

func TestGeneratedHTTPMessagingJourneyUsesProviderEvidenceAndExplicitTasks(t *testing.T) {
	db := testdb.Open(t)
	pool := db.Owner
	now := time.Date(2026, time.July, 29, 14, 0, 0, 0, time.UTC)
	accessModule := access.New(db.As(testdb.Portal), func() time.Time { return now })
	_, err := access.New(pool, func() time.Time { return now }).Provision(context.Background(), access.Provisioning{
		Environment: "test",
		RequestedBy: "messaging-http-test",
		Practices: []access.PracticeProvision{{
			Key:       "message-http-practice",
			Name:      "Message HTTP Practice",
			Locations: []access.LocationProvision{{Key: "message-http-office", Name: "Message HTTP Office"}},
			AccessGrants: []access.AccessGrantProvision{{
				Key:           "message-http-staff",
				Email:         "staff@message-http.test",
				Role:          access.RoleStaff,
				LocationScope: access.LocationScopeAll,
			}},
		}},
	})
	if err != nil {
		t.Fatalf("provision Messaging HTTP fixture: %v", err)
	}
	identity := access.Identity{
		Subject:       "message-http-staff",
		Email:         "staff@message-http.test",
		EmailVerified: true,
	}
	authorization := testaccess.Activate(t, accessModule, identity)
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("create Messaging HTTP webhook key: %v", err)
	}
	workModule := work.New(db.As(testdb.Portal), accessModule, func() time.Time { return now })
	messageProvider := &httpMessageProvider{}
	messageModuleConfig := messaging.Config{
		WebhookPublicKeys:  [][]byte{publicKey},
		AttachmentStore:    messaging.NewMemoryAttachmentStore(),
		MediaPublicBaseURL: "https://ingress.example/v1/provider/messaging-media",
		MediaSigningKey:    bytes.Repeat([]byte{9}, 32),
	}
	messageModule := messaging.New(
		db.As(testdb.Portal),
		accessModule,
		workModule,
		messageProvider,
		messageModuleConfig,
		func() time.Time { return now },
	)
	messageModuleWorker := messaging.New(
		db.As(testdb.Worker),
		accessModule,
		workModule,
		messageProvider,
		messageModuleConfig,
		func() time.Time { return now },
	)
	messageModuleProvider := messaging.New(
		db.As(testdb.Provider),
		accessModule,
		workModule,
		messageProvider,
		messageModuleConfig,
		func() time.Time { return now },
	)
	if err := messaging.New(
		pool,
		accessModule,
		workModule,
		messageProvider,
		messageModuleConfig,
		func() time.Time { return now },
	).Provision(
		context.Background(),
		[]messaging.LocationProvision{{
			PracticeKey:        "message-http-practice",
			LocationKey:        "message-http-office",
			Sender:             "+17275550100",
			MessagingProfileID: "profile-http",
		}},
	); err != nil {
		t.Fatalf("provision Messaging HTTP sender: %v", err)
	}
	serviceAuthenticator, err := access.NewServiceAuthenticator(
		access.ServiceCredential{
			Token: "message-http-service-token",
			Identity: access.ServiceIdentity{
				Subject:       "message-http-service",
				PracticeID:    authorization.Practice.ID,
				LocationScope: access.LocationScopeAll,
				Capabilities:  []access.ServiceCapability{access.ServiceCapabilityHumanHandoff},
			},
		},
		access.ServiceCredential{
			Token: "message-http-secondary-token",
			Identity: access.ServiceIdentity{
				Subject:       "message-http-secondary",
				PracticeID:    authorization.Practice.ID,
				LocationScope: access.LocationScopeAll,
				Capabilities:  []access.ServiceCapability{access.ServiceCapabilityIngestAIInteraction},
			},
		},
	)
	if err != nil {
		t.Fatalf("create Messaging HTTP service authenticator: %v", err)
	}
	callingModule := humancalling.New(
		db.As(testdb.Portal),
		accessModule,
		httpCallingProvider{},
		humancalling.Config{},
		nil,
	)
	portalHandler, err := httpapi.NewPortal(
		httpapi.Config{
			AllowedOrigins: []string{"http://localhost:3000"},
			AcquireTimeout: time.Second,
		},
		db.As(testdb.Portal),
		httpapi.PortalDependencies{
			Access:               accessModule,
			Authenticator:        staticAuthenticator{"message-token": identity},
			Calling:              callingModule,
			Interactions:         interaction.New(db.As(testdb.Portal), accessModule, nil),
			Messaging:            messageModule,
			Work:                 workModule,
			Workspace:            workspace.New(db.As(testdb.Portal), accessModule),
			ServiceAuthenticator: serviceAuthenticator,
		},
	)
	if err != nil {
		t.Fatalf("create Messaging HTTP portal: %v", err)
	}
	portal := httptest.NewServer(portalHandler)
	defer portal.Close()

	sendBody, _ := json.Marshal(api.SendMessageRequest{
		PracticeId:     parsedUUID(t, authorization.Practice.ID),
		LocationId:     parsedUUID(t, authorization.Locations[0].ID),
		Destination:    stringPointer("(727) 555-0199"),
		Body:           "Your records are ready.",
		IdempotencyKey: "http-message-send-1",
	})
	sent := request(
		t,
		portal.Client(),
		http.MethodPost,
		portal.URL+"/v1/messages",
		"message-token",
		sendBody,
	)
	if sent.StatusCode != http.StatusCreated {
		t.Fatalf("send Message status = %d, body = %s", sent.StatusCode, readBody(t, sent))
	}
	var receipt api.MessageReceipt
	decode(t, sent, &receipt)
	if receipt.Message.Delivery != api.MessageDeliveryStateSending ||
		receipt.Message.Sender != "+17275550100" ||
		receipt.Message.Destination != "+17275550199" {
		t.Fatalf("durable HTTP Message = %#v", receipt)
	}
	senderOf := func(message api.Message) string {
		if message.CreatedBy == nil || message.CreatedBy.Email == nil {
			return ""
		}
		return string(*message.CreatedBy.Email)
	}
	if senderOf(receipt.Message) != identity.Email {
		t.Fatalf("sent Message sender = %q, want %q", senderOf(receipt.Message), identity.Email)
	}
	replayed := request(t, portal.Client(), http.MethodPost, portal.URL+"/v1/messages", "message-token", sendBody)
	var replay api.MessageReceipt
	decode(t, replayed, &replay)
	if replay.Message.Id != receipt.Message.Id || senderOf(replay.Message) != identity.Email {
		t.Fatalf("replayed Message = %s sender %q, want %s sender %q", replay.Message.Id, senderOf(replay.Message), receipt.Message.Id, identity.Email)
	}
	if len(messageProvider.commands) != 0 {
		t.Fatalf("browser request contacted provider: %#v", messageProvider.commands)
	}
	if processed, err := messageModuleWorker.ProcessNextCommand(context.Background()); err != nil || !processed {
		t.Fatalf("process HTTP Message command = %t, %v", processed, err)
	}

	ingressHandler, err := httpapi.NewProviderIngress(
		httpapi.Config{AcquireTimeout: time.Second},
		db.As(testdb.Provider),
		humancalling.New(
			db.As(testdb.Provider),
			nil,
			nil,
			humancalling.Config{
				WebhookPublicKeys: [][]byte{publicKey},
			},
			nil,
		),
		messageModuleProvider,
	)
	if err != nil {
		t.Fatalf("create Messaging provider ingress: %v", err)
	}
	ingress := httptest.NewServer(ingressHandler)
	defer ingress.Close()
	now = now.Add(time.Minute)
	delivery := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.finalized","id":"http-delivery-event","occurred_at":"%s","payload":{"id":"http-provider-message-1","from":{"phone_number":"+17275550100"},"to":[{"phone_number":"+17275550199","status":"delivered"}]}}}`,
		now.Format(time.RFC3339),
	))
	deliverSignedWebhook(
		t,
		ingress.Client(),
		ingress.URL+"/v1/provider/telnyx/messaging-webhooks/"+
			messageProvider.commands[0].CallbackToken,
		delivery,
		now,
		privateKey,
	)
	if processed, err := messageModuleWorker.ProcessNextReceipt(context.Background()); err != nil || !processed {
		t.Fatalf("process HTTP delivery receipt = %t, %v", processed, err)
	}

	now = now.Add(time.Minute)
	inbound := []byte(fmt.Sprintf(
		`{"data":{"record_type":"event","event_type":"message.received","id":"http-inbound-event","occurred_at":"%s","payload":{"id":"http-provider-inbound-1","from":{"phone_number":"+17275550199"},"to":[{"phone_number":"+17275550100","status":"webhook_delivered"}],"text":"Can I move my appointment?"}}}`,
		now.Format(time.RFC3339),
	))
	deliverSignedWebhook(
		t,
		ingress.Client(),
		ingress.URL+"/v1/provider/telnyx/messaging-webhooks",
		inbound,
		now,
		privateKey,
	)
	if processed, err := messageModuleWorker.ProcessNextReceipt(context.Background()); err != nil || !processed {
		t.Fatalf("process HTTP inbound receipt = %t, %v", processed, err)
	}

	engagementTimelineURL := portal.URL + "/v1/engagements/timeline/query"
	timelineBody, _ := json.Marshal(map[string]any{
		"practiceId": authorization.Practice.ID,
		"phone":      "+17275550199",
	})
	timelineResponse := request(
		t,
		portal.Client(),
		http.MethodPost,
		engagementTimelineURL,
		"message-token",
		timelineBody,
	)
	if timelineResponse.StatusCode != http.StatusOK {
		t.Fatalf("timeline status = %d, body = %s", timelineResponse.StatusCode, readBody(t, timelineResponse))
	}
	var timeline api.ConversationTimelinePage
	decode(t, timelineResponse, &timeline)
	var timelineMessages []api.Message
	for _, item := range timeline.Items {
		if item.Message != nil {
			timelineMessages = append(timelineMessages, *item.Message)
		}
	}
	if len(timelineMessages) != 2 ||
		timelineMessages[0].Delivery != api.MessageDeliveryStateDelivered ||
		timelineMessages[1].Direction != api.MessageDirectionINBOUND ||
		timelineMessages[1].Body != "Can I move my appointment?" {
		t.Fatalf("HTTP conversation timeline = %#v", timeline)
	}
	if senderOf(timelineMessages[0]) != identity.Email || senderOf(timelineMessages[1]) != "" {
		t.Fatalf("timeline senders = %q/%q, want %q for the staff text and none for the inbound text", senderOf(timelineMessages[0]), senderOf(timelineMessages[1]), identity.Email)
	}
	threadID := timelineMessages[1].Thread.Id
	taskResponse := request(
		t,
		portal.Client(),
		http.MethodPost,
		portal.URL+"/v1/messages/"+timelineMessages[1].Id.String()+"/follow-up-task",
		"message-token",
		[]byte(`{}`),
	)
	if taskResponse.StatusCode != http.StatusCreated {
		t.Fatalf("create Message Task status = %d, body = %s", taskResponse.StatusCode, readBody(t, taskResponse))
	}
	var task api.Task
	decode(t, taskResponse, &task)
	if task.Origin != api.STAFFMESSAGEFOLLOWUP ||
		task.MessageId == nil ||
		task.MessageThreadId == nil ||
		task.State != api.TaskStateOPEN {
		t.Fatalf("HTTP Message Task = %#v", task)
	}
	taskQueryBody, _ := json.Marshal(api.TaskQueryRequest{
		PracticeId: parsedUUID(t, authorization.Practice.ID),
	})
	taskQueryResponse := request(
		t,
		portal.Client(),
		http.MethodPost,
		portal.URL+"/v1/tasks/query",
		"message-token",
		taskQueryBody,
	)
	if taskQueryResponse.StatusCode != http.StatusOK {
		t.Fatalf("query projected Task status = %d, body = %s", taskQueryResponse.StatusCode, readBody(t, taskQueryResponse))
	}
	var taskPage api.TaskPage
	decode(t, taskQueryResponse, &taskPage)
	if len(taskPage.Items) != 2 {
		t.Fatalf("expected separate staff follow-up and automatic review: %#v", taskPage)
	}
	origins := map[api.TaskOrigin]bool{}
	for _, item := range taskPage.Items {
		origins[item.Origin] = true
		if item.ConversationThreadId == nil || *item.ConversationThreadId != threadID || item.LocationId != task.LocationId || item.MessageId == nil || *item.MessageId != *task.MessageId {
			t.Fatalf("review/follow-up source scope: %#v", item)
		}
	}
	if !origins[api.STAFFMESSAGEFOLLOWUP] || !origins[api.INBOUNDMESSAGEREVIEW] {
		t.Fatalf("review merged with staff follow-up: %#v", origins)
	}
	readTaskResponse := request(
		t,
		portal.Client(),
		http.MethodGet,
		portal.URL+"/v1/tasks/"+task.Id.String(),
		"message-token",
		nil,
	)
	if readTaskResponse.StatusCode != http.StatusOK {
		t.Fatalf("read projected Task status = %d, body = %s", readTaskResponse.StatusCode, readBody(t, readTaskResponse))
	}
	var readTask api.Task
	decode(t, readTaskResponse, &readTask)
	if readTask.ConversationThreadId == nil ||
		*readTask.ConversationThreadId != threadID {
		t.Fatalf("HTTP Task conversation projection = %#v", readTask)
	}
	var engagementCallID string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO human_calling_calls (
			practice_id,
			location_id,
			provider_termination,
			terminal_outcome,
			disposition_outcome,
			ended_at,
			direction,
			entry_point,
			destination_phone,
			outbound_caller_id,
			initiating_subject,
			outbound_idempotency_key,
			outbound_input_fingerprint,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, 'NO_ANSWER', 'RESOLVED', 'NO_FOLLOW_UP', $3,
			'OUTBOUND', 'STANDALONE', $4, '+17275550100', $5,
			'history-call', $6, $3, $3
		)
		RETURNING id::text
	`, authorization.Practice.ID, authorization.Locations[0].ID, now,
		"+17275550199", identity.Subject, make([]byte, 32),
	).Scan(&engagementCallID); err != nil {
		t.Fatalf("create Engagement History Call: %v", err)
	}
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO human_calling_call_legs (
			call_id, role, sequence, staff_subject, staff_session_id, state,
			provider_call_control_id, provider_call_leg_id,
			answered_at, bridge_pending_at, bridged_at, ending_at, ended_at,
			created_at, updated_at
		) VALUES ($1, 'STAFF', 1, $2, 'history-session', 'ENDED',
			'history-staff-control', 'history-staff-leg', $3, $3, $3, $3, $3, $3, $3)
	`, engagementCallID, identity.Subject, now); err != nil {
		t.Fatalf("create Engagement History Staff CallLeg: %v", err)
	}
	engagementResponse := request(
		t,
		portal.Client(),
		http.MethodPost,
		engagementTimelineURL,
		"message-token",
		timelineBody,
	)
	if engagementResponse.StatusCode != http.StatusOK {
		t.Fatalf(
			"Engagement History status = %d, body = %s",
			engagementResponse.StatusCode,
			readBody(t, engagementResponse),
		)
	}
	var engagement api.ConversationTimelinePage
	decode(t, engagementResponse, &engagement)
	types := map[api.ConversationTimelineItemType]bool{}
	evidence := append([]api.ConversationTimelineItem(nil), engagement.Items...)
	for _, item := range engagement.Items {
		if item.Type == "CALL_HISTORY" {
			if item.Entries == nil || len(*item.Entries) == 0 {
				t.Fatal("empty call history")
			}
			evidence = append(evidence, (*item.Entries)...)
		}
	}
	for _, item := range evidence {
		types[item.Type] = true
		switch item.Type {
		case api.ConversationTimelineItemTypeMESSAGE:
			if item.Message == nil ||
				item.Message.Thread.LocationName != authorization.Locations[0].Name {
				t.Fatalf("Location-labeled Message history = %#v", item)
			}
		case api.ConversationTimelineItemTypeCALL:
			if item.Call == nil ||
				item.Call.LocationName != authorization.Locations[0].Name {
				t.Fatalf("Location-labeled Call history = %#v", item)
			}
		case api.ConversationTimelineItemTypeTASK:
			if item.Task == nil ||
				item.Task.LocationName != authorization.Locations[0].Name {
				t.Fatalf("Location-labeled Task history = %#v", item)
			}
		}
	}
	if !types[api.ConversationTimelineItemTypeMESSAGE] ||
		!types[api.ConversationTimelineItemTypeCALL] ||
		!types[api.ConversationTimelineItemTypeTASK] {
		t.Fatalf("combined Engagement History = %#v", engagement)
	}
	pagedIDs := map[string]bool{}
	cursor := ""
	for pageNumber := 0; pageNumber < 10; pageNumber++ {
		pageRequest := map[string]any{
			"practiceId": authorization.Practice.ID,
			"phone":      "+17275550199",
			"limit":      2,
		}
		if cursor != "" {
			pageRequest["cursor"] = cursor
		}
		pageBody, _ := json.Marshal(pageRequest)
		pageResponse := request(
			t,
			portal.Client(),
			http.MethodPost,
			engagementTimelineURL,
			"message-token",
			pageBody,
		)
		if pageResponse.StatusCode != http.StatusOK {
			t.Fatalf(
				"paged Engagement History cursor %q status = %d, body = %s",
				cursor,
				pageResponse.StatusCode,
				readBody(t, pageResponse),
			)
		}
		var page api.ConversationTimelinePage
		decode(t, pageResponse, &page)
		for index, item := range page.Items {
			key := string(item.Type) + ":" + item.Id.String()
			if pagedIDs[key] {
				t.Fatalf("duplicate paged Engagement History item %s", key)
			}
			pagedIDs[key] = true
			if index > 0 &&
				page.Items[index-1].OccurredAt.After(item.OccurredAt) {
				t.Fatalf("Engagement History page is not chronological: %#v", page)
			}
		}
		cursor = page.NextCursor
		if cursor == "" {
			break
		}
	}
	if len(pagedIDs) != len(engagement.Items) {
		t.Fatalf(
			"paged Engagement History items = %d, want %d",
			len(pagedIDs),
			len(engagement.Items),
		)
	}

	png := append(
		[]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'},
		bytes.Repeat([]byte{0}, 64)...,
	)
	uploadBody, _ := json.Marshal(api.UploadMessageAttachmentRequest{
		PracticeId:    parsedUUID(t, authorization.Practice.ID),
		LocationId:    parsedUUID(t, authorization.Locations[0].ID),
		FileName:      "photo.png",
		ContentType:   api.UploadMessageAttachmentRequestContentTypeImagepng,
		ContentBase64: base64.StdEncoding.EncodeToString(png),
	})
	uploadedResponse := request(
		t,
		portal.Client(),
		http.MethodPost,
		portal.URL+"/v1/attachments",
		"message-token",
		uploadBody,
	)
	if uploadedResponse.StatusCode != http.StatusCreated {
		t.Fatalf(
			"upload attachment status = %d, body = %s",
			uploadedResponse.StatusCode,
			readBody(t, uploadedResponse),
		)
	}
	var uploaded api.MessageAttachment
	decode(t, uploadedResponse, &uploaded)
	attachmentID := uploaded.Id
	attachmentSendBody, _ := json.Marshal(api.SendMessageRequest{
		PracticeId:     parsedUUID(t, authorization.Practice.ID),
		LocationId:     parsedUUID(t, authorization.Locations[0].ID),
		ThreadId:       &threadID,
		Body:           "",
		AttachmentId:   &attachmentID,
		IdempotencyKey: "http-message-attachment-1",
	})
	attachmentSendResponse := request(
		t,
		portal.Client(),
		http.MethodPost,
		portal.URL+"/v1/messages",
		"message-token",
		attachmentSendBody,
	)
	if attachmentSendResponse.StatusCode != http.StatusCreated {
		t.Fatalf(
			"send attachment status = %d, body = %s",
			attachmentSendResponse.StatusCode,
			readBody(t, attachmentSendResponse),
		)
	}
	var attachmentReceipt api.MessageReceipt
	decode(t, attachmentSendResponse, &attachmentReceipt)
	if len(attachmentReceipt.Message.Attachments) != 1 ||
		attachmentReceipt.Message.Attachments[0].Id != attachmentID ||
		attachmentReceipt.Message.Body != "" {
		t.Fatalf("HTTP media-only Message = %#v", attachmentReceipt)
	}
	downloaded := request(
		t,
		portal.Client(),
		http.MethodGet,
		portal.URL+"/v1/attachments/"+attachmentID.String(),
		"message-token",
		nil,
	)
	if downloaded.StatusCode != http.StatusOK ||
		downloaded.Header.Get("Content-Type") != "image/png" ||
		!bytes.Equal([]byte(readBody(t, downloaded)), png) {
		t.Fatalf("authorized attachment response = %d, %#v", downloaded.StatusCode, downloaded.Header)
	}
}

type httpMessageProvider struct {
	commands []messaging.ProviderCommand
}

func (provider *httpMessageProvider) Send(
	_ context.Context,
	command messaging.ProviderCommand,
) (messaging.ProviderResult, error) {
	provider.commands = append(provider.commands, command)
	return messaging.ProviderResult{MessageID: "http-provider-message-1"}, nil
}

func (*httpMessageProvider) Reconcile(
	_ context.Context,
	_ string,
) (messaging.ProviderResult, error) {
	return messaging.ProviderResult{}, nil
}

func deliverSignedWebhook(
	t *testing.T,
	client *http.Client,
	target string,
	body []byte,
	now time.Time,
	privateKey ed25519.PrivateKey,
) {
	t.Helper()
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	signature := base64.StdEncoding.EncodeToString(ed25519.Sign(
		privateKey,
		append([]byte(timestamp+"|"), body...),
	))
	request, err := http.NewRequest(http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("telnyx-timestamp", timestamp)
	request.Header.Set("telnyx-signature-ed25519", signature)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("webhook status = %d, body = %s", response.StatusCode, readBody(t, response))
	}
}

func parsedUUID(t *testing.T, value string) uuid.UUID {
	t.Helper()
	parsed, err := uuid.Parse(value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func stringPointer(value string) *string {
	return &value
}
