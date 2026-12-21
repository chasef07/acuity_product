package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/api"
	"github.com/chasef07/acuity_product/backend/internal/authn"
	"github.com/chasef07/acuity_product/backend/internal/contactcontext"
	"github.com/chasef07/acuity_product/backend/internal/humancalling"
	"github.com/chasef07/acuity_product/backend/internal/insurance"
	"github.com/chasef07/acuity_product/backend/internal/interaction"
	"github.com/chasef07/acuity_product/backend/internal/knowledge"
	"github.com/chasef07/acuity_product/backend/internal/messaging"
	"github.com/chasef07/acuity_product/backend/internal/observability"
	"github.com/chasef07/acuity_product/backend/internal/work"
	"github.com/chasef07/acuity_product/backend/internal/workspace"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type IdentityAuthenticator interface {
	Authenticate(context.Context, string) (access.Identity, error)
}

type EventStreamer interface {
	Stream(
		http.ResponseWriter,
		*http.Request,
		access.Identity,
		string,
		string,
	) error
	Ready() bool
}

type ServiceAuthenticator interface {
	AuthenticateService(context.Context, string) (access.ServiceIdentity, error)
}

type Config struct {
	AllowedOrigins []string
	AcquireTimeout time.Duration
	RequestTimeout time.Duration
	Observer       observability.Observer
}

type PortalDependencies struct {
	Knowledge            *knowledge.Module
	InsuranceRevisions   *insurance.Revisions
	Access               *access.Module
	Authenticator        IdentityAuthenticator
	Calling              *humancalling.Module
	Interactions         *interaction.Module
	Messaging            *messaging.Module
	Work                 *work.Module
	Workspace            *workspace.Module
	ServiceAuthenticator ServiceAuthenticator
}

type RealtimeDependencies struct {
	Access        *access.Module
	Authenticator IdentityAuthenticator
	Events        EventStreamer
}

type Server struct {
	knowledge          *knowledge.Module
	insuranceRevisions *insurance.Revisions
	role               string
	config             Config
	pool               *pgxpool.Pool
	access             *access.Module
	authenticator      IdentityAuthenticator
	events             EventStreamer
	calling            *humancalling.Module
	interactions       *interaction.Module
	messaging          *messaging.Module
	work               *work.Module
	workspace          *workspace.Module
	serviceAuth        ServiceAuthenticator
	observer           observability.Observer
	analyticsActive    atomic.Int32
}

type serverDependencies struct {
	knowledge          *knowledge.Module
	insuranceRevisions *insurance.Revisions
	access             *access.Module
	authenticator      IdentityAuthenticator
	events             EventStreamer
	calling            *humancalling.Module
	interactions       *interaction.Module
	messaging          *messaging.Module
	work               *work.Module
	workspace          *workspace.Module
	serviceAuth        ServiceAuthenticator
}

func NewPortal(
	config Config,
	pool *pgxpool.Pool,
	dependencies PortalDependencies,
) (http.Handler, error) {
	if dependencies.Access == nil ||
		dependencies.Authenticator == nil ||
		dependencies.Calling == nil ||
		dependencies.Interactions == nil ||
		dependencies.Messaging == nil ||
		dependencies.Work == nil ||
		dependencies.Workspace == nil ||
		dependencies.ServiceAuthenticator == nil {
		return nil, fmt.Errorf("portal dependencies are required")
	}
	return newServer("portal-api", config, pool, serverDependencies{
		knowledge:          dependencies.Knowledge,
		insuranceRevisions: dependencies.InsuranceRevisions,
		access:             dependencies.Access,
		authenticator:      dependencies.Authenticator,
		calling:            dependencies.Calling,
		interactions:       dependencies.Interactions,
		messaging:          dependencies.Messaging,
		work:               dependencies.Work,
		workspace:          dependencies.Workspace,
		serviceAuth:        dependencies.ServiceAuthenticator,
	})
}

func NewRealtime(
	config Config,
	pool *pgxpool.Pool,
	dependencies RealtimeDependencies,
) (http.Handler, error) {
	if dependencies.Access == nil ||
		dependencies.Authenticator == nil ||
		dependencies.Events == nil {
		return nil, fmt.Errorf("realtime dependencies are required")
	}
	return newServer("realtime", config, pool, serverDependencies{
		access:        dependencies.Access,
		authenticator: dependencies.Authenticator,
		events:        dependencies.Events,
	})
}

func NewProviderIngress(
	config Config,
	pool *pgxpool.Pool,
	calling *humancalling.Module,
	messagingModule *messaging.Module,
) (http.Handler, error) {
	if calling == nil || messagingModule == nil {
		return nil, fmt.Errorf("provider-ingress dependencies are required")
	}
	return newServer("provider-ingress", config, pool, serverDependencies{
		calling:   calling,
		messaging: messagingModule,
	})
}

func newServer(
	role string,
	config Config,
	pool *pgxpool.Pool,
	dependencies serverDependencies,
) (http.Handler, error) {
	if pool == nil {
		return nil, fmt.Errorf("database pool is required")
	}
	if config.AcquireTimeout <= 0 {
		return nil, fmt.Errorf("positive acquisition timeout is required")
	}
	if config.RequestTimeout <= 0 {
		config.RequestTimeout = config.AcquireTimeout
	}

	server := &Server{
		knowledge:          dependencies.knowledge,
		insuranceRevisions: dependencies.insuranceRevisions,
		role:               role,
		config:             config,
		pool:               pool,
		access:             dependencies.access,
		authenticator:      dependencies.authenticator,
		events:             dependencies.events,
		calling:            dependencies.calling,
		interactions:       dependencies.interactions,
		messaging:          dependencies.messaging,
		work:               dependencies.work,
		workspace:          dependencies.workspace,
		serviceAuth:        dependencies.serviceAuth,
		observer:           config.Observer,
	}
	generated := api.HandlerWithOptions(server, api.StdHTTPServerOptions{
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, _ error) {
			server.writeError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "The request is invalid.", false)
		},
	})
	return server.withRequestMetadata(generated), nil
}

func (server *Server) GetLiveness(w http.ResponseWriter, _ *http.Request) {
	server.writeJSON(w, http.StatusOK, api.Health{
		Role:   healthRole(server.role),
		Status: api.Ok,
	})
}

func (server *Server) GetReadiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), server.config.AcquireTimeout)
	defer cancel()
	if err := server.pool.Ping(ctx); err != nil {
		server.writeError(w, r, http.StatusServiceUnavailable, "UNAVAILABLE", "A required dependency is unavailable.", true)
		return
	}
	if server.role == "realtime" && !server.events.Ready() {
		server.writeError(w, r, http.StatusServiceUnavailable, "UNAVAILABLE", "A required dependency is unavailable.", true)
		return
	}
	server.writeJSON(w, http.StatusOK, api.Health{
		Role:   healthRole(server.role),
		Status: api.Ok,
	})
}

func (server *Server) DiscoverAccess(w http.ResponseWriter, r *http.Request) {
	if !server.portalOnly(w, r) {
		return
	}
	identity, ok := server.authenticate(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	discovery, err := server.access.DiscoverActor(ctx, identity)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := discoveryResponse(discovery)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) GetWorkspace(
	w http.ResponseWriter,
	r *http.Request,
	params api.GetWorkspaceParams,
) {
	if !server.portalOnly(w, r) {
		return
	}
	identity, ok := server.authenticate(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	authorization, err := server.access.ResolveActor(
		ctx,
		identity,
		params.PracticeId.String(),
		params.LocationId.String(),
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := workspaceResponse(authorization)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) AddLocation(
	w http.ResponseWriter,
	r *http.Request,
	practiceID uuid.UUID,
) {
	if !server.portalOnly(w, r) {
		return
	}
	identity, ok := server.authenticate(w, r)
	if !ok {
		return
	}
	var body api.AddLocationRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	mutation, err := server.access.AddLocation(ctx, access.AddLocationCommand{
		Identity:   identity,
		PracticeID: practiceID.String(),
		Key:        body.Key,
		Name:       body.Name,
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := locationMutationResponse(mutation)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusCreated, response)
}

func (server *Server) GetEvents(
	w http.ResponseWriter,
	r *http.Request,
	params api.GetEventsParams,
) {
	if server.role != "realtime" {
		server.writeError(w, r, http.StatusNotFound, "NOT_FOUND", "The requested interface is not available in this runtime role.", false)
		return
	}
	identity, ok := server.authenticate(w, r)
	if !ok {
		return
	}
	if err := server.events.Stream(
		w,
		r,
		identity,
		params.PracticeId.String(),
		params.LocationId.String(),
	); err != nil {
		server.writeDomainError(w, r, err)
	}
}

func (server *Server) CreateHandoff(w http.ResponseWriter, r *http.Request) {
	if !server.portalOnly(w, r) {
		return
	}
	service, ok := server.authenticateService(w, r)
	if !ok {
		return
	}
	var body api.CreateHandoffRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	input, valid := normalizeCreateHandoffRequest(body)
	if !valid {
		server.writeDomainError(w, r, humancalling.ErrInvalidInput)
		return
	}
	if !service.Allows(access.ServiceCapabilityHumanHandoff) ||
		service.PracticeID != input.practiceID.String() {
		server.writeError(w, r, http.StatusForbidden, "ACCESS_DENIED", "The requested access is not available.", false)
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	handoff, err := server.calling.CreateHandoff(ctx, humancalling.CreateHandoffCommand{
		Service:        service,
		OfficeKey:      input.officeKey,
		LocationID:     input.locationID,
		SourceCallID:   input.sourceCallID,
		IdempotencyKey: input.idempotencyKey,
		Contact: humancalling.ContactContext{
			Phone:          input.contact.Phone,
			PhoneSource:    stringValue(input.contact.PhoneSource),
			DisplayName:    stringValue(input.contact.DisplayName),
			NameSource:     stringValue(input.contact.NameSource),
			TransferReason: stringValue(input.contact.TransferReason),
			ReasonSource:   stringValue(input.contact.ReasonSource),
		},
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	handoffID, err := uuid.Parse(handoff.ID)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusCreated, api.Handoff{
		Id:             handoffID,
		SipDestination: handoff.SIPDestination,
		ExpiresAt:      handoff.ExpiresAt,
	})
}

type createHandoffRequest struct {
	contact        api.ContactContextInput
	idempotencyKey string
	locationID     string
	officeKey      string
	practiceID     openapi_types.UUID
	sourceCallID   string
}

func normalizeCreateHandoffRequest(body api.CreateHandoffRequest) (createHandoffRequest, bool) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return createHandoffRequest{}, false
	}
	var input struct {
		Contact        api.ContactContextInput `json:"contact"`
		IdempotencyKey string                  `json:"idempotencyKey"`
		LocationID     *openapi_types.UUID     `json:"locationId"`
		OfficeKey      *string                 `json:"officeKey"`
		PracticeID     openapi_types.UUID      `json:"practiceId"`
		SourceCallID   string                  `json:"sourceCallId"`
	}
	if err := json.Unmarshal(encoded, &input); err != nil ||
		(input.LocationID == nil) == (input.OfficeKey == nil) {
		return createHandoffRequest{}, false
	}
	result := createHandoffRequest{
		contact:        input.Contact,
		idempotencyKey: input.IdempotencyKey,
		practiceID:     input.PracticeID,
		sourceCallID:   input.SourceCallID,
	}
	if input.OfficeKey != nil {
		result.officeKey = *input.OfficeKey
	} else {
		result.locationID = input.LocationID.String()
	}
	return result, true
}

func (server *Server) CreateStaffTask(w http.ResponseWriter, r *http.Request) {
	if !server.portalOnly(w, r) {
		return
	}
	service, ok := server.authenticateService(w, r)
	if !ok {
		return
	}
	var body api.CreateStaffTaskRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	if body.Source != api.Agent {
		server.writeDomainError(w, r, work.ErrInvalidInput)
		return
	}
	var patientID, patientDOB, patientName string
	if body.Patient != nil {
		patientID = stringValue(body.Patient.Id)
		patientDOB = stringValue(body.Patient.Dob)
		patientName = stringValue(body.Patient.Name)
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	task, status, err := server.work.CreateAITask(ctx, work.CreateAITaskCommand{
		Service:                 service,
		OfficeKey:               body.OfficeKey,
		OfficePhone:             body.OfficePhone,
		InboundOfficePhone:      stringValue(body.InboundOfficePhone),
		SourceCallID:            body.CallId,
		IdempotencyKey:          body.IdempotencyKey,
		Phone:                   body.CallerPhone,
		CallerName:              patientName,
		CompatibilityPatientID:  patientID,
		CompatibilityPatientDOB: patientDOB,
		Summary:                 body.Summary,
		Message:                 body.Message,
		Category:                work.TaskCategory(body.Category),
		Urgency:                 work.TaskUrgency(body.Urgency),
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	taskID, err := uuid.Parse(task.ID)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	httpStatus := http.StatusCreated
	if status == work.TaskDuplicate {
		httpStatus = http.StatusOK
	}
	server.writeJSON(w, httpStatus, api.StaffTaskReceipt{
		Category: api.StaffTaskCategory(task.Category),
		Status:   api.StaffTaskReceiptStatus(status),
		TaskId:   taskID,
		Urgency:  api.StaffTaskUrgency(task.Urgency),
	})
}

func (server *Server) IngestAIInteraction(w http.ResponseWriter, r *http.Request) {
	if !server.portalOnly(w, r) {
		return
	}
	service, ok := server.authenticateService(w, r)
	if !ok {
		return
	}
	var body api.AIInteractionIngestRequest
	if !server.decodeJSONLimit(w, r, &body, 8*1024*1024) {
		return
	}
	command := interaction.IngestCommand{
		Service:         service,
		Kind:            interaction.MessageKind(body.Kind),
		OfficeKey:       stringValue(body.OfficeKey),
		SourceCallID:    body.SourceCallId,
		CallerPhone:     body.CallerPhone,
		OfficePhone:     body.OfficePhone,
		StartedAt:       body.StartedAt,
		EndedAt:         body.EndedAt,
		Status:          interaction.CallStatus(body.Status),
		Summary:         stringValue(body.Summary),
		Transcript:      rawJSON(body.Transcript),
		CloseoutPayload: rawJSON(body.CloseoutPayload),
	}
	if body.AppointmentOutcome != nil {
		command.Appointment = &interaction.AppointmentEvidence{
			Action:             interaction.AppointmentAction(body.AppointmentOutcome.Action),
			OccurredAt:         body.AppointmentOutcome.OccurredAt,
			ExternalPatientID:  stringValue(body.AppointmentOutcome.ExternalPatientId),
			OldAppointmentID:   stringValue(body.AppointmentOutcome.OldAppointmentId),
			NewAppointmentID:   stringValue(body.AppointmentOutcome.NewAppointmentId),
			BookingResult:      rawJSON(body.AppointmentOutcome.BookingResult),
			CancellationResult: rawJSON(body.AppointmentOutcome.CancellationResult),
		}
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	stored, status, err := server.interactions.Ingest(ctx, command)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	interactionID, err := uuid.Parse(stored.ID)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	httpStatus := http.StatusOK
	if status == interaction.StatusCreated {
		httpStatus = http.StatusCreated
	}
	server.writeJSON(w, httpStatus, api.AIInteractionReceipt{
		InteractionId: interactionID,
		Status:        api.AIInteractionReceiptStatus(status),
	})
}

func (server *Server) GetAIInteraction(
	w http.ResponseWriter,
	r *http.Request,
	interactionID openapi_types.UUID,
) {
	if !server.portalOnly(w, r) {
		return
	}
	identity, ok := server.authenticate(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	stored, err := server.interactions.Read(ctx, identity, interactionID.String())
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := aiInteractionDetailResponse(stored)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) QueryOperatorAIAnalytics(
	w http.ResponseWriter,
	r *http.Request,
) {
	if !server.portalOnly(w, r) {
		return
	}
	identity, ok := server.authenticate(w, r)
	if !ok {
		return
	}
	var body api.OperatorAIAnalyticsQueryRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	if !validCallLabelFilters(body.Intent, body.Outcome) {
		server.writeDomainError(w, r, interaction.ErrInvalidInput)
		return
	}
	ctx, finish, ok := server.beginAnalytics(w, r)
	if !ok {
		return
	}
	defer finish()
	page, err := server.interactions.QueryAnalytics(
		ctx,
		interaction.QueryAnalyticsCommand{
			Identity:     identity,
			PracticeID:   body.PracticeId.String(),
			LocationID:   uuidString(body.LocationId),
			Range:        interaction.AnalyticsRange(body.Range),
			Cursor:       stringValue(body.Cursor),
			Limit:        intValue(body.Limit),
			Intent:       stringValue(body.Intent),
			Outcome:      stringValue(body.Outcome),
			FailuresOnly: body.FailuresOnly != nil && *body.FailuresOnly,
			FailingJudge: stringValue(body.FailingJudge),
			JudgeResult:  stringValue(body.JudgeResult),
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := operatorAIAnalyticsPageResponse(page)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) GetOperatorAIInteractionAnalytics(
	w http.ResponseWriter,
	r *http.Request,
	interactionID openapi_types.UUID,
) {
	if !server.portalOnly(w, r) {
		return
	}
	identity, ok := server.authenticate(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	detail, err := server.interactions.ReadOperatorAnalytics(
		ctx,
		identity,
		interactionID.String(),
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := operatorAIInteractionAnalyticsResponse(detail)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) ReceiveTelnyxWebhook(w http.ResponseWriter, r *http.Request) {
	if server.role != "provider-ingress" {
		server.writeError(w, r, http.StatusNotFound, "NOT_FOUND", "The requested interface is not available in this runtime role.", false)
		return
	}
	startedAt := time.Now()
	outcome := observability.WebhookUnavailable
	defer func() {
		observability.Record(
			server.observer,
			observability.WebhookAcknowledged(outcome, time.Since(startedAt)),
		)
	}()
	raw, err := io.ReadAll(io.LimitReader(r.Body, 256*1024+1))
	if err != nil || len(raw) > 256*1024 {
		outcome = observability.WebhookInvalid
		server.writeError(w, r, http.StatusBadRequest, "INVALID_WEBHOOK", "The provider webhook is invalid.", false)
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	receipt, err := server.calling.ReceiveWebhook(
		ctx,
		raw,
		r.Header.Get("telnyx-timestamp"),
		r.Header.Get("telnyx-signature-ed25519"),
	)
	if err != nil {
		if errors.Is(err, humancalling.ErrInvalidWebhook) {
			outcome = observability.WebhookInvalid
			server.writeError(w, r, http.StatusBadRequest, "INVALID_WEBHOOK", "The provider webhook is invalid.", false)
			return
		}
		server.writeDomainError(w, r, err)
		return
	}
	outcome = observability.WebhookAccepted
	if receipt.Duplicate {
		outcome = observability.WebhookDuplicate
	}
	w.WriteHeader(http.StatusNoContent)
}

func (server *Server) AcquireSoftphone(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.SoftphoneLeaseRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	state, err := server.calling.AcquireSoftphone(ctx, identity, body.SessionId, body.Takeover)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, softphoneResponse(state))
}

func (server *Server) SetCallingReadiness(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.CallingReadinessRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	state, err := server.calling.SetReadiness(ctx, humancalling.ReadinessCommand{
		Identity:        identity,
		SessionID:       body.SessionId,
		Registered:      body.Registered,
		MicrophoneReady: body.MicrophoneReady,
		AudioReady:      body.AudioReady,
		SessionHealthy:  body.SessionHealthy,
		Available:       body.Available,
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, softphoneResponse(state))
}

func (server *Server) IssueCallingMediaToken(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.MediaTokenRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	token, err := server.calling.IssueMediaJWT(ctx, identity, body.SessionId)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, api.MediaToken{
		Token:     token.Token,
		ExpiresAt: token.ExpiresAt,
	})
}

func (server *Server) GetCallingState(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	observability.Record(
		server.observer,
		observability.CallingChangeReported(r.Header.Get("X-Calling-Change")),
	)
	ctx, cancel := server.requestContext(r)
	defer cancel()
	validator := r.Header.Get("X-Calling-State-ETag")
	if validator == "" {
		validator = r.Header.Get("If-None-Match")
	}
	state, notModified, err := server.calling.ReadCallingStateConditionally(
		ctx,
		identity,
		validator,
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	if notModified {
		w.Header().Set("ETag", state.ETag)
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("ETag", state.ETag)
	response, err := callingStateResponse(state)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) GetCallingCall(
	w http.ResponseWriter,
	r *http.Request,
	callID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	call, err := server.calling.ReadCall(ctx, identity, callID.String())
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := callingCallResponse(call)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) ListStaffTransferCandidates(
	w http.ResponseWriter,
	r *http.Request,
	callID openapi_types.UUID,
	params api.ListStaffTransferCandidatesParams,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	candidates, err := server.calling.ListTransferCandidates(
		ctx, identity, callID.String(), params.SessionId,
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response := api.StaffTransferCandidateList{
		Items: make([]api.StaffTransferCandidate, 0, len(candidates)),
	}
	for _, candidate := range candidates {
		response.Items = append(response.Items, api.StaffTransferCandidate{
			Subject: candidate.Subject,
			Email:   openapi_types.Email(candidate.Email),
		})
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) RequestStaffTransfer(
	w http.ResponseWriter,
	r *http.Request,
	callID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.StaffTransferRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	transfer, err := server.calling.RequestStaffTransfer(
		ctx, humancalling.RequestStaffTransferCommand{
			Identity: identity, CallID: callID.String(), SessionID: body.SessionId,
			RecipientSubject: body.RecipientSubject, IdempotencyKey: body.IdempotencyKey,
			HandoffNote: stringValue(body.HandoffNote), ExpectedVersion: body.ExpectedVersion,
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := staffTransferResponse(transfer)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusAccepted, response)
}

func (server *Server) DeclineStaffTransfer(
	w http.ResponseWriter,
	r *http.Request,
	transferID openapi_types.UUID,
) {
	server.respondStaffTransfer(w, r, transferID, staffTransferDecline)
}

func (server *Server) CancelStaffTransfer(
	w http.ResponseWriter,
	r *http.Request,
	transferID openapi_types.UUID,
) {
	server.respondStaffTransfer(w, r, transferID, staffTransferCancel)
}

type staffTransferResponseAction uint8

const (
	staffTransferDecline staffTransferResponseAction = iota
	staffTransferCancel
)

func (server *Server) respondStaffTransfer(
	w http.ResponseWriter,
	r *http.Request,
	transferID openapi_types.UUID,
	action staffTransferResponseAction,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.StaffTransferResponseRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	command := humancalling.RespondStaffTransferCommand{
		Identity: identity, TransferID: transferID.String(), SessionID: body.SessionId,
	}
	var transfer humancalling.StaffTransfer
	var err error
	switch action {
	case staffTransferDecline:
		transfer, err = server.calling.DeclineStaffTransfer(ctx, command)
	case staffTransferCancel:
		transfer, err = server.calling.CancelStaffTransfer(ctx, command)
	default:
		server.writeDomainError(w, r, humancalling.ErrInvalidInput)
		return
	}
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := staffTransferResponse(transfer)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) QueryEngagementTimeline(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.EngagementTimelineQueryRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	server.engagementTimeline(w, r, identity, body)
}

func (server *Server) GetEngagementTimeline(
	w http.ResponseWriter,
	r *http.Request,
	phone string,
	params api.GetEngagementTimelineParams,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	server.engagementTimeline(w, r, identity, api.EngagementTimelineQueryRequest{
		PracticeId: params.PracticeId,
		Phone:      phone,
		Cursor:     params.Cursor,
		Limit:      params.Limit,
	})
}

func (server *Server) engagementTimeline(
	w http.ResponseWriter,
	r *http.Request,
	identity access.Identity,
	body api.EngagementTimelineQueryRequest,
) {
	normalized, err := contactcontext.NormalizePhone(body.Phone)
	if err != nil {
		server.writeError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "The request is invalid.", false)
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	timeline, err := server.workspace.QueryPhoneTimeline(
		ctx,
		workspace.QueryPhoneTimelineCommand{
			Identity:   identity,
			PracticeID: body.PracticeId.String(),
			Phone:      normalized,
			Cursor:     stringValue(body.Cursor),
			Limit:      intValue(body.Limit),
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := conversationTimelineResponse(timeline)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) QueryEngagementSummary(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.EngagementSummaryQueryRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	server.engagementSummary(w, r, identity, body)
}

func (server *Server) GetEngagementSummary(
	w http.ResponseWriter,
	r *http.Request,
	phone string,
	params api.GetEngagementSummaryParams,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	server.engagementSummary(w, r, identity, api.EngagementSummaryQueryRequest{
		PracticeId: params.PracticeId,
		Phone:      phone,
	})
}

func (server *Server) engagementSummary(
	w http.ResponseWriter,
	r *http.Request,
	identity access.Identity,
	body api.EngagementSummaryQueryRequest,
) {
	normalized, err := contactcontext.NormalizePhone(body.Phone)
	if err != nil {
		server.writeError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "The request is invalid.", false)
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	summary, err := server.workspace.QueryPhoneSummary(
		ctx,
		workspace.QueryPhoneSummaryCommand{
			Identity:   identity,
			PracticeID: body.PracticeId.String(),
			Phone:      normalized,
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := phoneSummaryResponse(summary)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) StartOutboundCall(
	w http.ResponseWriter,
	r *http.Request,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.StartOutboundCallRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	call, err := server.calling.StartOutboundCall(
		ctx,
		humancalling.StartOutboundCallCommand{
			Identity:       identity,
			SessionID:      body.SessionId,
			IdempotencyKey: body.IdempotencyKey,
			TaskID:         uuidString(body.TaskId),
			PracticeID:     uuidString(body.PracticeId),
			LocationID:     uuidString(body.LocationId),
			Destination:    stringValue(body.Destination),
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := callingCallResponse(call)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusCreated, response)
}

func (server *Server) ConfirmCallingMediaReady(
	w http.ResponseWriter,
	r *http.Request,
	callID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.ConfirmCallingMediaRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	call, err := server.calling.ConfirmOutboundMedia(
		ctx,
		humancalling.ConfirmOutboundMediaCommand{
			Identity:   identity,
			SessionID:  body.SessionId,
			CallID:     callID.String(),
			MediaToken: body.MediaToken,
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := callingCallResponse(call)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) GetTaskOutboundEligibility(
	w http.ResponseWriter,
	r *http.Request,
	taskID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	eligibility, err := server.calling.TaskOutboundEligibility(
		ctx,
		identity,
		taskID.String(),
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, api.OutboundCallEligibility{
		Eligible: eligibility.Eligible,
		Reason:   eligibility.Reason,
	})
}

func (server *Server) RetryOutboundCall(
	w http.ResponseWriter,
	r *http.Request,
	callID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.RetryOutboundCallRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	call, err := server.calling.RetryOutboundCall(
		ctx,
		humancalling.RetryOutboundCallCommand{
			Identity:       identity,
			SessionID:      body.SessionId,
			IdempotencyKey: body.IdempotencyKey,
			CallID:         callID.String(),
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := callingCallResponse(call)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusCreated, response)
}

func (server *Server) IssueCallingVoicemailPlayback(
	w http.ResponseWriter,
	r *http.Request,
	callID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	capability, err := server.calling.IssueVoicemailPlayback(
		ctx,
		identity,
		callID.String(),
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, api.VoicemailPlaybackCapability{
		Token:     capability.Token,
		ExpiresAt: capability.ExpiresAt,
	})
}

func (server *Server) IssueCallingRecordingPlayback(
	w http.ResponseWriter,
	r *http.Request,
	callID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	capability, err := server.calling.IssueCallRecordingPlayback(
		ctx,
		identity,
		callID.String(),
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, api.RecordingPlaybackCapability{
		Token:     capability.Token,
		ExpiresAt: capability.ExpiresAt,
	})
}

func (server *Server) GetCallingVoicemailPlayback(
	w http.ResponseWriter,
	r *http.Request,
	token string,
	params api.GetCallingVoicemailPlaybackParams,
) {
	if !server.portalOnly(w, r) {
		return
	}
	server.streamCallingPlayback(
		w, r, token, stringValue(params.Range), humancalling.PlaybackVoicemail,
		server.calling.OpenVoicemailPlayback,
	)
}

func (server *Server) GetCallingRecordingPlayback(
	w http.ResponseWriter,
	r *http.Request,
	token string,
	params api.GetCallingRecordingPlaybackParams,
) {
	if !server.portalOnly(w, r) {
		return
	}
	server.streamCallingPlayback(
		w, r, token, stringValue(params.Range), humancalling.PlaybackCallRecording,
		server.calling.OpenCallRecordingPlayback,
	)
}

func (server *Server) streamCallingPlayback(
	w http.ResponseWriter,
	r *http.Request,
	token string,
	rangeHeader string,
	kind humancalling.PlaybackKind,
	open func(
		context.Context,
		context.Context,
		string,
		string,
	) (humancalling.PlaybackContent, error),
) {
	ctx, cancel := server.requestContext(r)
	defer cancel()
	content, err := open(
		ctx,
		r.Context(),
		token,
		rangeHeader,
	)
	if err != nil {
		server.writePlaybackError(w, r, err, kind)
		return
	}
	if err := content.Validate(rangeHeader); err != nil {
		if content.Body != nil {
			_ = content.Body.Close()
		}
		content.Complete(err)
		server.writePlaybackError(w, r, err, kind)
		return
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
	w.Header().Set("Content-Type", safeAudioContentType(content.ContentType))
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Disposition", "inline")
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if length, ok := safeContentLength(content.ContentLength); ok {
		w.Header().Set("Content-Length", length)
	}
	if content.StatusCode == http.StatusPartialContent {
		w.Header().Set("Content-Range", content.ContentRange)
	}
	w.WriteHeader(content.StatusCode)
	_, copyErr := io.Copy(w, content.Body)
	closeErr := content.Body.Close()
	streamErr := copyErr
	if streamErr == nil {
		streamErr = closeErr
	}
	content.Complete(streamErr)
	if copyErr != nil {
		panic(http.ErrAbortHandler)
	}
}

func safeAudioContentType(value string) string {
	value = strings.ToLower(strings.TrimSpace(strings.Split(value, ";")[0]))
	switch value {
	case "audio/mpeg", "audio/mp3", "audio/wav", "audio/x-wav":
		return value
	default:
		return "audio/mpeg"
	}
}

func safeContentLength(value string) (string, bool) {
	value = strings.TrimSpace(value)
	length, err := strconv.ParseInt(value, 10, 64)
	return value, err == nil && length >= 0
}

func (server *Server) RequestCallingHangup(
	w http.ResponseWriter,
	r *http.Request,
	callID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.CallingControlRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	call, err := server.calling.RequestHangup(
		ctx,
		identity,
		body.SessionId,
		callID.String(),
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := callingCallResponse(call)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusAccepted, response)
}

func (server *Server) RecordCallingDisposition(
	w http.ResponseWriter,
	r *http.Request,
	callID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.CallingDispositionRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	var closures []work.CallTaskClosure
	if body.Closures != nil {
		for _, closure := range *body.Closures {
			closures = append(closures, work.CallTaskClosure{
				TaskID:          closure.TaskId.String(),
				Reason:          work.CloseReason(closure.Reason),
				ExpectedVersion: closure.ExpectedVersion,
			})
		}
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	result, err := server.calling.RecordDisposition(
		ctx,
		identity,
		body.SessionId,
		callID.String(),
		humancalling.Disposition(body.Outcome),
		closures,
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	callResponse, err := callingCallResponse(result.Call)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	closed, err := parseUUIDs(result.Closures.Closed)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	alreadyClosed, err := parseUUIDs(result.Closures.AlreadyClosed)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	changed, err := parseUUIDs(result.Closures.Changed)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	recorded := api.CallingDispositionOutcome(result.Outcome)
	response := api.CallingDispositionResult{
		Call: callResponse, ClosedTaskIds: &closed, AlreadyClosedTaskIds: &alreadyClosed,
		ChangedTaskIds: &changed, RecordedOutcome: &recorded,
	}
	if result.TaskID != "" {
		taskID, err := uuid.Parse(result.TaskID)
		if err != nil {
			server.writeDomainError(w, r, err)
			return
		}
		response.TaskId = &taskID
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) QueryTasks(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.TaskQueryRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ordering := work.TaskOrderingPriority
	if body.Ordering != nil {
		ordering = work.TaskOrdering(*body.Ordering)
	}
	state := work.TaskOpen
	if body.State != nil {
		state = work.TaskState(*body.State)
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	page, err := server.workspace.QueryTasks(ctx, workspace.QueryTasksCommand{
		Kind:           stringValue((*string)(body.Kind)),
		IncludeCounts:  body.IncludeCounts,
		Responsibility: stringValue((*string)(body.Responsibility)),
		Category:       work.TaskCategory(stringValue((*string)(body.Category))),
		Grouped:        body.Grouped != nil && *body.Grouped,
		Identity:       identity,
		PracticeID:     body.PracticeId.String(),
		LocationID:     uuidString(body.LocationId),
		Search:         stringValue(body.Search),
		State:          state,
		Ordering:       ordering,
		Cursor:         stringValue(body.Cursor),
		Limit:          intValue(body.Limit),
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := taskPageResponse(page)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) QueryPatientWork(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.PatientWorkQueryRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	page, err := server.workspace.QueryPatientWork(ctx, workspace.QueryPatientWorkCommand{
		Identity:   identity,
		PracticeID: body.PracticeId.String(),
		LocationID: uuidString(body.LocationId),
		Search:     stringValue(body.Search),
		Scope:      workspace.PatientWorkScope(stringValue((*string)(body.Scope))),
		Filter:     workspace.PatientWorkFilter(stringValue((*string)(body.Filter))),
		Groups:     patientWorkGroups(body.Groups),
		Cursor:     stringValue(body.Cursor),
		Limit:      intValue(body.Limit),
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := patientWorkPageResponse(page)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) ReadTask(
	w http.ResponseWriter,
	r *http.Request,
	taskID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	task, err := server.workspace.ReadTask(ctx, identity, taskID.String())
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := taskResponse(task)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) RenameTask(
	w http.ResponseWriter,
	r *http.Request,
	taskID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.RenameTaskRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	task, err := server.work.RenameTask(ctx, work.RenameTaskCommand{
		Identity:        identity,
		TaskID:          taskID.String(),
		ExpectedVersion: body.ExpectedVersion,
		Title:           body.Title,
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := taskResponse(task)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) CompleteTask(
	w http.ResponseWriter,
	r *http.Request,
	taskID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.CompleteTaskRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	task, err := server.work.CompleteTask(ctx, work.CompleteTaskCommand{
		Identity:        identity,
		TaskID:          taskID.String(),
		ExpectedVersion: body.ExpectedVersion,
		Reason:          staffCloseReason(body.Reason),
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := taskResponse(task)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) ChangeTaskCategory(
	w http.ResponseWriter,
	r *http.Request,
	taskID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.ChangeTaskCategoryRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	task, err := server.work.ChangeTaskCategory(ctx, work.ChangeTaskCategoryCommand{
		Identity:        identity,
		TaskID:          taskID.String(),
		ExpectedVersion: body.ExpectedVersion,
		Category:        work.TaskCategory(body.Category),
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := taskResponse(task)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) ReopenTask(
	w http.ResponseWriter,
	r *http.Request,
	taskID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.TaskTransitionRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	task, err := server.work.ReopenTask(ctx, work.ReopenTaskCommand{
		Identity:        identity,
		TaskID:          taskID.String(),
		ExpectedVersion: body.ExpectedVersion,
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := taskResponse(task)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) SendMessage(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.SendMessageRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	message, status, err := server.messaging.Send(ctx, messaging.SendCommand{
		Identity:       identity,
		PracticeID:     body.PracticeId.String(),
		LocationID:     body.LocationId.String(),
		ThreadID:       uuidString(body.ThreadId),
		Destination:    stringValue(body.Destination),
		Body:           body.Body,
		TaskID:         uuidString(body.TaskId),
		AttachmentID:   uuidString(body.AttachmentId),
		IdempotencyKey: body.IdempotencyKey,
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	converted, err := messageResponse(message)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	httpStatus := http.StatusCreated
	if status == messaging.MessageDuplicate {
		httpStatus = http.StatusOK
	}
	server.writeJSON(w, httpStatus, api.MessageReceipt{
		Message: converted,
		Status:  api.MessageReceiptStatus(status),
	})
}

func (server *Server) UploadMessageAttachment(
	w http.ResponseWriter,
	r *http.Request,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.UploadMessageAttachmentRequest
	if !server.decodeJSONLimit(w, r, &body, 900*1024) {
		return
	}
	content, err := base64.StdEncoding.DecodeString(body.ContentBase64)
	if err != nil {
		server.writeDomainError(w, r, messaging.ErrInvalidInput)
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	attachment, err := server.messaging.UploadAttachment(
		ctx,
		messaging.UploadAttachmentCommand{
			Identity:     identity,
			PracticeID:   body.PracticeId.String(),
			LocationID:   body.LocationId.String(),
			FileName:     body.FileName,
			DeclaredType: string(body.ContentType),
			Content:      content,
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := messageAttachmentResponse(attachment)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusCreated, response)
}

func (server *Server) GetMessageAttachment(
	w http.ResponseWriter,
	r *http.Request,
	attachmentID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	content, err := server.messaging.OpenAttachment(
		ctx,
		identity,
		attachmentID.String(),
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	writeAttachmentContent(w, content)
}

func (server *Server) RetryInboundMessageAttachment(
	w http.ResponseWriter,
	r *http.Request,
	attachmentID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.RetryMessageAttachmentRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	attachment, err := server.messaging.RetryAttachment(
		ctx,
		messaging.RetryAttachmentCommand{
			Identity:     identity,
			AttachmentID: attachmentID.String(),
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := messageAttachmentResponse(attachment)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) SendMessageAgain(
	w http.ResponseWriter,
	r *http.Request,
	messageID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.SendMessageAgainRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	message, status, err := server.messaging.SendAgain(
		ctx,
		messaging.SendAgainCommand{
			Identity:                  identity,
			MessageID:                 messageID.String(),
			IdempotencyKey:            body.IdempotencyKey,
			DuplicateRiskAcknowledged: body.DuplicateRiskAcknowledged,
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := messageResponse(message)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	httpStatus := http.StatusCreated
	if status == messaging.MessageDuplicate {
		httpStatus = http.StatusOK
	}
	server.writeJSON(w, httpStatus, api.MessageReceipt{
		Message: response,
		Status:  api.MessageReceiptStatus(status),
	})
}

func (server *Server) CreateMessageFollowUpTask(
	w http.ResponseWriter,
	r *http.Request,
	messageID openapi_types.UUID,
) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.CreateMessageFollowUpTaskRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	task, status, err := server.messaging.CreateFollowUpTask(
		ctx,
		messaging.CreateFollowUpTaskCommand{
			Identity:  identity,
			MessageID: messageID.String(),
			Title:     stringValue(body.Title),
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := taskResponse(task)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	httpStatus := http.StatusCreated
	if status == work.TaskDuplicate {
		httpStatus = http.StatusOK
	}
	server.writeJSON(w, httpStatus, response)
}

func (server *Server) ReceiveTelnyxMessagingWebhook(
	w http.ResponseWriter,
	r *http.Request,
) {
	server.receiveMessagingWebhook(w, r, "")
}

func (server *Server) ReceiveCorrelatedTelnyxMessagingWebhook(
	w http.ResponseWriter,
	r *http.Request,
	callbackToken string,
) {
	server.receiveMessagingWebhook(w, r, callbackToken)
}

func (server *Server) GetProviderMessageMedia(
	w http.ResponseWriter,
	r *http.Request,
	attachmentID openapi_types.UUID,
	params api.GetProviderMessageMediaParams,
) {
	if server.role != "provider-ingress" || server.messaging == nil {
		server.writeError(w, r, http.StatusNotFound, "NOT_FOUND", "The requested interface is not available in this runtime role.", false)
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	content, err := server.messaging.OpenProviderAttachment(
		ctx,
		attachmentID.String(),
		params.Expires,
		params.Signature,
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	writeAttachmentContent(w, content)
}

func (server *Server) receiveMessagingWebhook(
	w http.ResponseWriter,
	r *http.Request,
	callbackToken string,
) {
	if server.role != "provider-ingress" || server.messaging == nil {
		server.writeError(w, r, http.StatusNotFound, "NOT_FOUND", "The requested interface is not available in this runtime role.", false)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 2*1024*1024+1))
	if err != nil || len(raw) > 2*1024*1024 {
		server.writeError(w, r, http.StatusBadRequest, "INVALID_WEBHOOK", "The provider webhook is invalid.", false)
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	if _, err := server.messaging.ReceiveWebhook(
		ctx,
		callbackToken,
		raw,
		r.Header.Get("telnyx-timestamp"),
		r.Header.Get("telnyx-signature-ed25519"),
	); err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (server *Server) GetOperatorCallingTimeline(
	w http.ResponseWriter,
	r *http.Request,
	callID openapi_types.UUID,
) {
	if !server.portalOnly(w, r) {
		return
	}
	identity, ok := server.authenticate(w, r)
	if !ok {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	timeline, err := server.calling.ReadOperatorTimeline(ctx, identity, callID.String())
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	response, err := operatorTimelineResponse(timeline)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, response)
}

func (server *Server) RequeueOperatorProviderReceipt(
	w http.ResponseWriter,
	r *http.Request,
	practiceID openapi_types.UUID,
	receiptReference string,
) {
	if !server.portalOnly(w, r) {
		return
	}
	identity, ok := server.authenticate(w, r)
	if !ok {
		return
	}
	decodedReference, err := base64.RawURLEncoding.DecodeString(receiptReference)
	if err != nil || len(decodedReference) != 32 {
		server.writeDomainError(w, r, humancalling.ErrInvalidInput)
		return
	}
	var body api.ProviderReceiptRecoveryRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	result, err := server.calling.RequeueQuarantinedReceipt(
		ctx,
		humancalling.RequeueQuarantinedReceiptCommand{
			Identity:         identity,
			PracticeID:       practiceID.String(),
			ReceiptReference: receiptReference,
		},
	)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, api.ProviderReceiptRecovery{
		ReceiptReference: receiptReference,
		State:            api.ProviderReceiptRecoveryState(result.State),
	})
}

func (server *Server) portalOnly(w http.ResponseWriter, r *http.Request) bool {
	if server.role == "portal-api" {
		return true
	}
	server.writeError(w, r, http.StatusNotFound, "NOT_FOUND", "The requested interface is not available in this runtime role.", false)
	return false
}

func (server *Server) portalIdentity(
	w http.ResponseWriter,
	r *http.Request,
) (access.Identity, bool) {
	if !server.portalOnly(w, r) {
		return access.Identity{}, false
	}
	return server.authenticate(w, r)
}

func (server *Server) authenticate(w http.ResponseWriter, r *http.Request) (access.Identity, bool) {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") || strings.Contains(strings.TrimPrefix(header, "Bearer "), " ") {
		server.writeError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "A valid credential is required.", false)
		return access.Identity{}, false
	}
	token := strings.TrimPrefix(header, "Bearer ")
	identity, err := server.authenticator.Authenticate(r.Context(), token)
	if errors.Is(err, authn.ErrKeysUnavailable) {
		server.writeError(w, r, http.StatusServiceUnavailable, "UNAVAILABLE", "Sign-in verification is temporarily unavailable.", true)
		return access.Identity{}, false
	}
	if err != nil {
		server.writeError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "A valid credential is required.", false)
		return access.Identity{}, false
	}
	return identity, true
}

func (server *Server) authenticateService(
	w http.ResponseWriter,
	r *http.Request,
) (access.ServiceIdentity, bool) {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") ||
		strings.Contains(strings.TrimPrefix(header, "Bearer "), " ") {
		server.writeError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "A valid credential is required.", false)
		return access.ServiceIdentity{}, false
	}
	identity, err := server.serviceAuth.AuthenticateService(
		r.Context(),
		strings.TrimPrefix(header, "Bearer "),
	)
	if err != nil {
		server.writeError(w, r, http.StatusUnauthorized, "UNAUTHENTICATED", "A valid credential is required.", false)
		return access.ServiceIdentity{}, false
	}
	return identity, true
}

func (server *Server) requestContext(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), server.config.RequestTimeout)
}

func (server *Server) decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	return server.decodeJSONLimit(w, r, target, 32*1024)
}

func (server *Server) decodeJSONLimit(
	w http.ResponseWriter,
	r *http.Request,
	target any,
	maximumBytes int64,
) bool {
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		server.writeError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "A JSON request body is required.", false)
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximumBytes))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		server.writeError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "The JSON request body is invalid.", false)
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		server.writeError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "The JSON request body is invalid.", false)
		return false
	}
	return true
}

func writeAttachmentContent(
	w http.ResponseWriter,
	content messaging.AttachmentContent,
) {
	w.Header().Set("Content-Type", content.Attachment.ContentType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(content.Content)))
	disposition := "inline"
	if content.Attachment.ContentType == "application/pdf" {
		disposition = "attachment"
		w.Header().Set("Content-Security-Policy", "sandbox")
	}
	w.Header().Set(
		"Content-Disposition",
		disposition+`; filename="`+messaging.AttachmentFileName(
			content.Attachment.ContentType,
		)+`"`,
	)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content.Content)
}

type domainErrorResponse struct {
	sentinels []error
	status    int
	code      string
	message   string
}

var domainErrorResponses = []domainErrorResponse{
	{
		[]error{
			access.ErrInvalidInput, humancalling.ErrInvalidInput, humancalling.ErrInvalidWebhook,
			interaction.ErrInvalidInput, messaging.ErrInvalidInput, work.ErrInvalidInput,
			workspace.ErrInvalidInput,
		},
		http.StatusBadRequest, "INVALID_REQUEST", "The request is invalid.",
	},
	{
		[]error{
			access.ErrDenied, humancalling.ErrDenied, humancalling.ErrInvalidHandoff,
			humancalling.ErrIneligible, interaction.ErrDenied, messaging.ErrDenied, work.ErrDenied,
			workspace.ErrDenied,
		},
		http.StatusForbidden, "ACCESS_DENIED", "The requested access is not available.",
	},
	{
		[]error{access.ErrLocationConflict},
		http.StatusConflict, "LOCATION_CONFLICT", "This Location key already belongs to a Location with a different name.",
	},
	{
		[]error{humancalling.ErrOccupied},
		http.StatusConflict, "CALL_OCCUPIED", "Another Call is pending or active.",
	},
	{
		[]error{humancalling.ErrConflict, humancalling.ErrExpired},
		http.StatusConflict, "CALL_CONFLICT", "The Call state changed. Refresh and try again.",
	},
	{
		[]error{work.ErrConflict},
		http.StatusConflict, "TASK_CONFLICT", "The Task state changed. Refresh and try again.",
	},
	{
		[]error{interaction.ErrConflict},
		http.StatusConflict, "INTERACTION_CONFLICT", "The source call conflicts with the stored Interaction.",
	},
	{
		[]error{messaging.ErrBlocked},
		http.StatusConflict, "MESSAGE_BLOCKED", "This conversation has opted out of outbound Messages.",
	},
	{
		[]error{messaging.ErrConflict},
		http.StatusConflict, "MESSAGE_CONFLICT", "The Message state changed. Refresh and try again.",
	},
}

func (server *Server) writeDomainError(w http.ResponseWriter, r *http.Request, err error) {
	for _, response := range domainErrorResponses {
		for _, sentinel := range response.sentinels {
			if errors.Is(err, sentinel) {
				server.writeError(w, r, response.status, response.code, response.message, false)
				return
			}
		}
	}
	if r.Context().Err() == nil {
		slog.Warn("request_failed", "route", r.Pattern, "error", err.Error())
	}
	server.writeError(w, r, http.StatusServiceUnavailable, "UNAVAILABLE", "A required dependency is unavailable.", true)
}

func (server *Server) writePlaybackError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
	kind humancalling.PlaybackKind,
) {
	var unavailable *humancalling.RecordingUnavailableError
	if !errors.As(err, &unavailable) {
		server.writeDomainError(w, r, err)
		return
	}
	label, title, code := playbackPresentation(kind)
	status := http.StatusServiceUnavailable
	message := title + " playback is temporarily unavailable. Try again."
	retryable := true
	switch unavailable.Reason {
	case humancalling.RecordingNotFound:
		status = http.StatusNotFound
		message = "This " + label + " is no longer available."
		retryable = false
	case humancalling.RecordingProviderAuth:
		message = title + " playback is temporarily unavailable. Contact support if this continues."
		retryable = false
	case humancalling.RecordingRateLimited:
		message = title + " playback is temporarily busy. Try again shortly."
		if unavailable.RetryAfter != "" {
			w.Header().Set("Retry-After", unavailable.RetryAfter)
		}
	case humancalling.RecordingProviderTimeout:
		status = http.StatusGatewayTimeout
		message = title + " playback timed out. Try again."
	}
	server.writeError(
		w,
		r,
		status,
		code,
		message,
		retryable,
	)
}

func playbackPresentation(kind humancalling.PlaybackKind) (string, string, string) {
	if kind == humancalling.PlaybackCallRecording {
		return "call recording", "Call recording", "CALL_RECORDING_UNAVAILABLE"
	}
	return "voicemail", "Voicemail", "VOICEMAIL_UNAVAILABLE"
}

func (server *Server) writeError(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	code string,
	message string,
	retryable bool,
) {
	server.writeJSON(w, status, errorEnvelope(r, code, message, retryable))
}

func errorEnvelope(r *http.Request, code, message string, retryable bool) api.ErrorEnvelope {
	var envelope api.ErrorEnvelope
	envelope.Error.Code = code
	envelope.Error.Message = message
	envelope.Error.CorrelationId = correlationID(r.Context())
	envelope.Error.Retryable = retryable
	return envelope
}

func (server *Server) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (server *Server) withRequestMetadata(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		correlation := strings.TrimSpace(r.Header.Get("X-Correlation-ID"))
		if correlation == "" || len(correlation) > 128 {
			correlation = newCorrelationID()
		}
		ctx := context.WithValue(r.Context(), correlationContextKey{}, correlation)
		w.Header().Set("X-Correlation-ID", correlation)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")

		if origin := r.Header.Get("Origin"); slices.Contains(server.config.AllowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, If-None-Match, X-Calling-Change, X-Calling-State-ETag, X-Correlation-ID")
			w.Header().Set("Access-Control-Expose-Headers", "ETag")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			if r.Method == http.MethodOptions {
				w.Header().Set("Access-Control-Max-Age", "600")
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		route := observability.AvailabilityRoute("")
		if server.role == "portal-api" {
			route = availabilityRoute(r.Method, r.URL.Path)
		}
		if diagnostic := diagnosticRoute(server.role, r.Method, r.URL.Path); diagnostic != "" {
			server.serveDiagnosticRoute(next, w, r.WithContext(ctx), diagnostic)
			return
		}
		if route == "" {
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		response := &statusResponseWriter{ResponseWriter: w}
		started := time.Now()
		completed := false
		defer func() {
			outcome, failureStage := availabilityResult(route, response.statusCode())
			if !completed {
				outcome = observability.AvailabilityUnavailable
				failureStage = observability.FailureHandler
			}
			observability.Record(server.observer, observability.BackendRequest(
				route,
				outcome,
				failureStage,
				time.Since(started),
			))
		}()
		next.ServeHTTP(response, r.WithContext(ctx))
		completed = true
	})
}

type statusResponseWriter struct {
	http.ResponseWriter
	status int
}

func (writer *statusResponseWriter) WriteHeader(status int) {
	if writer.status != 0 {
		return
	}
	writer.status = status
	writer.ResponseWriter.WriteHeader(status)
}

func (writer *statusResponseWriter) Write(body []byte) (int, error) {
	if writer.status == 0 {
		writer.WriteHeader(http.StatusOK)
	}
	return writer.ResponseWriter.Write(body)
}

func (writer *statusResponseWriter) statusCode() int {
	if writer.status == 0 {
		return http.StatusOK
	}
	return writer.status
}

func availabilityRoute(method string, path string) observability.AvailabilityRoute {
	if method != http.MethodGet {
		return ""
	}
	switch path {
	case string(observability.AvailabilityAccess):
		return observability.AvailabilityAccess
	case string(observability.AvailabilityCallingState):
		return observability.AvailabilityCallingState
	default:
		return ""
	}
}

func availabilityResult(
	route observability.AvailabilityRoute,
	status int,
) (observability.AvailabilityOutcome, observability.FailureStage) {
	available := status == http.StatusOK ||
		(route == observability.AvailabilityCallingState && status == http.StatusNotModified)
	if available {
		return observability.AvailabilityAvailable, observability.FailureNone
	}
	switch status {
	case http.StatusUnauthorized:
		return observability.AvailabilityUnavailable, observability.FailureAuthentication
	case http.StatusForbidden:
		return observability.AvailabilityUnavailable, observability.FailureAuthorization
	}
	if status >= 500 {
		return observability.AvailabilityUnavailable, observability.FailureDependency
	}
	return observability.AvailabilityUnavailable, observability.FailureHandler
}

type correlationContextKey struct{}

func correlationID(ctx context.Context) string {
	value, _ := ctx.Value(correlationContextKey{}).(string)
	if value == "" {
		return newCorrelationID()
	}
	return value
}

func newCorrelationID() string {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "correlation-unavailable"
	}
	return hex.EncodeToString(value)
}

func healthRole(role string) api.HealthRole {
	switch role {
	case "portal-api":
		return api.PortalApi
	case "provider-ingress":
		return api.ProviderIngress
	default:
		return api.Realtime
	}
}

func discoveryResponse(discovery access.Discovery) (api.AccessDiscovery, error) {
	response := api.AccessDiscovery{
		Actor:            actorResponse(discovery.Actor),
		PlatformOperator: discovery.PlatformOperator,
		Practices:        make([]api.PracticeAccess, 0, len(discovery.Practices)),
	}
	for _, practice := range discovery.Practices {
		practiceResponse, err := practiceResponse(practice.Practice)
		if err != nil {
			return api.AccessDiscovery{}, err
		}
		item := api.PracticeAccess{
			Id:        practiceResponse.Id,
			Name:      practiceResponse.Name,
			Version:   practiceResponse.Version,
			Locations: []api.Location{},
		}
		if practice.Membership != nil {
			membership, err := membershipResponse(*practice.Membership)
			if err != nil {
				return api.AccessDiscovery{}, err
			}
			item.Membership = &membership
		}
		for _, location := range practice.Locations {
			converted, err := locationResponse(location)
			if err != nil {
				return api.AccessDiscovery{}, err
			}
			item.Locations = append(item.Locations, converted)
		}
		response.Practices = append(response.Practices, item)
	}
	return response, nil
}

func workspaceResponse(authorization access.Authorization) (api.WorkspaceSnapshot, error) {
	if authorization.ActiveLocation == nil {
		return api.WorkspaceSnapshot{}, access.ErrDenied
	}
	practice, err := practiceResponse(authorization.Practice)
	if err != nil {
		return api.WorkspaceSnapshot{}, err
	}
	location, err := locationResponse(*authorization.ActiveLocation)
	if err != nil {
		return api.WorkspaceSnapshot{}, err
	}
	var membership *api.Membership
	if authorization.Membership.ID != "" {
		converted, err := membershipResponse(authorization.Membership)
		if err != nil {
			return api.WorkspaceSnapshot{}, err
		}
		membership = &converted
	}
	response := api.WorkspaceSnapshot{
		SchemaVersion:    api.N20260724,
		Version:          authorization.Practice.Version,
		State:            api.EMPTY,
		Actor:            actorResponse(authorization.Actor),
		Practice:         practice,
		Location:         location,
		Membership:       membership,
		PlatformOperator: authorization.PlatformOperator,
		Navigation: []api.NavigationItem{
			{Id: api.Tasks, Label: "Tasks", Enabled: true},
			{Id: api.Messages, Label: "Messages", Enabled: true},
			{Id: api.CallCenter, Label: "Call Center", Enabled: false},
			{Id: api.Recordings, Label: "Recordings", Enabled: false},
			{Id: api.Settings, Label: "Settings", Enabled: false},
		},
	}
	return response, nil
}

func locationMutationResponse(mutation access.LocationMutation) (api.LocationMutation, error) {
	location, err := locationResponse(mutation.Location)
	if err != nil {
		return api.LocationMutation{}, err
	}
	auditID, err := uuid.Parse(mutation.Audit.ID)
	if err != nil {
		return api.LocationMutation{}, err
	}
	practiceID, err := uuid.Parse(mutation.Audit.PracticeID)
	if err != nil {
		return api.LocationMutation{}, err
	}
	return api.LocationMutation{
		Location:        location,
		PracticeVersion: mutation.PracticeVersion,
		Audit: api.AuditEvent{
			Id:           auditID,
			ActorSubject: mutation.Audit.ActorSubject,
			PracticeId:   practiceID,
			Action:       mutation.Audit.Action,
			CreatedAt:    mutation.Audit.CreatedAt,
		},
	}, nil
}

func actorResponse(actor access.Actor) api.Actor {
	return api.Actor{
		Subject: actor.Subject,
		Email:   openapi_types.Email(actor.Email),
		Type:    api.ActorType(actor.Type),
	}
}

func practiceResponse(practice access.Practice) (api.Practice, error) {
	id, err := uuid.Parse(practice.ID)
	if err != nil {
		return api.Practice{}, err
	}
	return api.Practice{Id: id, Name: practice.Name, Version: practice.Version}, nil
}

func locationResponse(location access.Location) (api.Location, error) {
	id, err := uuid.Parse(location.ID)
	if err != nil {
		return api.Location{}, err
	}
	return api.Location{Id: id, Name: location.Name}, nil
}

func membershipResponse(membership access.Membership) (api.Membership, error) {
	id, err := uuid.Parse(membership.ID)
	if err != nil {
		return api.Membership{}, err
	}
	return api.Membership{
		Id:            id,
		Role:          api.MembershipRole(membership.Role),
		LocationScope: api.MembershipLocationScope(membership.LocationScope),
	}, nil
}

func softphoneResponse(state humancalling.SoftphoneState) api.SoftphoneState {
	return api.SoftphoneState{
		SessionId:            state.SessionID,
		LeaseExpiresAt:       state.LeaseExpiresAt,
		Owner:                state.Owner,
		Available:            state.Available,
		ActiveCallId:         state.ActiveCallID,
		PendingOutcomeCallId: state.PendingOutcomeCallID,
	}
}

func callingStateResponse(state humancalling.CallingState) (api.CallingState, error) {
	response := api.CallingState{
		Softphone:      softphoneResponse(state.Softphone),
		Ringing:        make([]api.RingingCallLeg, 0, len(state.Ringing)),
		StaffTransfers: make([]api.StaffTransfer, 0, len(state.Transfers)),
	}
	if state.PracticeIDs != nil {
		practiceIDs := make([]openapi_types.UUID, 0, len(state.PracticeIDs))
		for _, value := range state.PracticeIDs {
			practiceID, err := uuid.Parse(value)
			if err != nil {
				return api.CallingState{}, err
			}
			practiceIDs = append(practiceIDs, practiceID)
		}
		response.CallingPracticeIds = &practiceIDs
	}
	for _, leg := range state.Ringing {
		callID, err := uuid.Parse(leg.CallID)
		if err != nil {
			return api.CallingState{}, err
		}
		callLegID, err := uuid.Parse(leg.CallLegID)
		if err != nil {
			return api.CallingState{}, err
		}
		practiceID, err := uuid.Parse(leg.PracticeID)
		if err != nil {
			return api.CallingState{}, err
		}
		locationID, err := uuid.Parse(leg.LocationID)
		if err != nil {
			return api.CallingState{}, err
		}
		response.Ringing = append(response.Ringing, api.RingingCallLeg{
			CallId: callID, CallLegId: callLegID, PracticeId: practiceID,
			MediaToken: leg.MediaToken,
			LocationId: locationID, LocationName: leg.LocationName,
			DisplayName: leg.DisplayName, Phone: leg.Phone,
			TransferReason: leg.TransferReason,
			State:          api.RingingCallLegState(leg.State), Version: leg.Version,
			CreatedAt: leg.CreatedAt, Deadline: leg.Deadline,
			OfferKind:       api.RingingCallLegOfferKind(leg.OfferKind),
			StaffTransferId: leg.StaffTransferID,
			OriginatorEmail: leg.OriginatorEmail,
			HandoffNote:     leg.HandoffNote,
		})
	}
	for _, transfer := range state.Transfers {
		converted, err := staffTransferResponse(transfer)
		if err != nil {
			return api.CallingState{}, err
		}
		response.StaffTransfers = append(response.StaffTransfers, converted)
	}
	convert := func(call *humancalling.CallingStateCall) (*api.CallingStateCall, error) {
		if call == nil {
			return nil, nil
		}
		callID, err := uuid.Parse(call.CallID)
		if err != nil {
			return nil, err
		}
		callLegID, err := uuid.Parse(call.CallLegID)
		if err != nil {
			return nil, err
		}
		practiceID, err := uuid.Parse(call.PracticeID)
		if err != nil {
			return nil, err
		}
		locationID, err := uuid.Parse(call.LocationID)
		if err != nil {
			return nil, err
		}
		return &api.CallingStateCall{
			CallId: callID, CallLegId: callLegID, PracticeId: practiceID,
			LocationId: locationID, LocationName: call.LocationName,
			State: call.State, Version: call.Version,
		}, nil
	}
	var err error
	if response.Bridged, err = convert(state.Bridged); err != nil {
		return api.CallingState{}, err
	}
	if response.Voicemail, err = convert(state.Voicemail); err != nil {
		return api.CallingState{}, err
	}
	if response.Disposition, err = convert(state.Disposition); err != nil {
		return api.CallingState{}, err
	}
	return response, nil
}

func staffTransferResponse(transfer humancalling.StaffTransfer) (api.StaffTransfer, error) {
	parse := func(value string) (uuid.UUID, error) { return uuid.Parse(value) }
	id, err := parse(transfer.ID)
	if err != nil {
		return api.StaffTransfer{}, err
	}
	callID, err := parse(transfer.CallID)
	if err != nil {
		return api.StaffTransfer{}, err
	}
	practiceID, err := parse(transfer.PracticeID)
	if err != nil {
		return api.StaffTransfer{}, err
	}
	locationID, err := parse(transfer.LocationID)
	if err != nil {
		return api.StaffTransfer{}, err
	}
	sourceLegID, err := parse(transfer.SourceCallLegID)
	if err != nil {
		return api.StaffTransfer{}, err
	}
	targetLegID, err := parse(transfer.TargetCallLegID)
	if err != nil {
		return api.StaffTransfer{}, err
	}
	customerLegID, err := parse(transfer.CustomerCallLegID)
	if err != nil {
		return api.StaffTransfer{}, err
	}
	return api.StaffTransfer{
		Id: id, CallId: callID, PracticeId: practiceID, LocationId: locationID,
		LocationName: transfer.LocationName, SourceCallLegId: sourceLegID,
		TargetCallLegId: targetLegID, CustomerCallLegId: customerLegID,
		RequestedBySubject: transfer.RequestedBySubject,
		RequestedByEmail:   transfer.RequestedByEmail,
		RecipientSubject:   transfer.RecipientSubject,
		RecipientEmail:     transfer.RecipientEmail,
		HandoffNote:        transfer.HandoffNote, State: api.StaffTransferState(transfer.State),
		FailureCode: transfer.FailureCode, ExpiresAt: transfer.ExpiresAt,
		CreatedAt: transfer.CreatedAt, TargetAnsweredAt: transfer.TargetAnsweredAt,
		BridgeObservedAt: transfer.BridgeObservedAt, CompletedAt: transfer.CompletedAt,
	}, nil
}

func callingCallResponse(call humancalling.Call) (api.CallingCall, error) {
	id, err := uuid.Parse(call.ID)
	if err != nil {
		return api.CallingCall{}, err
	}
	practiceID, err := uuid.Parse(call.PracticeID)
	if err != nil {
		return api.CallingCall{}, err
	}
	locationID, err := uuid.Parse(call.LocationID)
	if err != nil {
		return api.CallingCall{}, err
	}
	response := api.CallingCall{
		Id:                  id,
		PracticeId:          practiceID,
		LocationId:          locationID,
		LocationName:        call.LocationName,
		Direction:           api.CallingCallDirection(call.Direction),
		EntryPoint:          api.CallingCallEntryPoint(call.EntryPoint),
		State:               api.CallState(call.State),
		Phone:               call.Phone,
		CallerId:            call.CallerID,
		PhoneSource:         call.PhoneSource,
		DisplayName:         call.DisplayName,
		NameSource:          call.NameSource,
		TransferReason:      call.TransferReason,
		ReasonSource:        call.ReasonSource,
		ProviderTermination: call.ProviderTermination,
		EndRequested:        call.EndRequested,
		RetryAllowed:        call.RetryAllowed,
		Version:             call.Version,
	}
	if call.DispositionDeadline != nil {
		response.DispositionDeadline = call.DispositionDeadline
	}
	if call.RecoveryTask != nil {
		id, err := uuid.Parse(call.RecoveryTask.ID)
		if err != nil {
			return api.CallingCall{}, err
		}
		response.RecoveryTask = &api.CallingRecoveryTask{
			Id:                      id,
			Title:                   call.RecoveryTask.Title,
			State:                   api.CallingRecoveryTaskState(call.RecoveryTask.State),
			RelatedInteractionCount: call.RecoveryTask.RelatedInteractionCount,
		}
	}
	if call.TaskID != "" {
		taskID, err := uuid.Parse(call.TaskID)
		if err != nil {
			return api.CallingCall{}, err
		}
		response.TaskId = &taskID
	}
	if call.RetryOfCallID != "" {
		retryID, err := uuid.Parse(call.RetryOfCallID)
		if err != nil {
			return api.CallingCall{}, err
		}
		response.RetryOfCallId = &retryID
	}
	if call.ConnectedAt != nil {
		response.ConnectedAt = call.ConnectedAt
	}
	if call.Voicemail.Outcome != "" {
		taskID, err := uuid.Parse(call.Voicemail.TaskID)
		if err != nil {
			return api.CallingCall{}, err
		}
		voicemail := api.CallingVoicemail{
			Outcome: api.CallingVoicemailOutcome(
				call.Voicemail.Outcome,
			),
			TaskId:          taskID,
			DurationSeconds: call.Voicemail.DurationSeconds,
		}
		if call.Voicemail.AudioState != "" {
			audioState := api.CallingVoicemailAudioState(
				call.Voicemail.AudioState,
			)
			voicemail.AudioState = &audioState
		}
		response.Voicemail = &voicemail
	}
	if call.Recording.AudioState != "" {
		response.Recording = &api.CallingRecording{
			AudioState:      api.CallingRecordingAudioState(call.Recording.AudioState),
			DurationSeconds: call.Recording.DurationSeconds,
		}
	}
	return response, nil
}

func staffCloseReason(reason *api.StaffTaskCloseReason) work.CloseReason {
	if reason == nil {
		return work.CloseReasonDone
	}
	return work.CloseReason(*reason)
}

func taskResponse(task work.Task) (api.Task, error) {
	id, err := uuid.Parse(task.ID)
	if err != nil {
		return api.Task{}, err
	}
	practiceID, err := uuid.Parse(task.PracticeID)
	if err != nil {
		return api.Task{}, err
	}
	locationID, err := uuid.Parse(task.LocationID)
	if err != nil {
		return api.Task{}, err
	}
	response := api.Task{
		Id:           id,
		PracticeId:   practiceID,
		LocationId:   locationID,
		LocationName: task.LocationName,
		Phone:        task.Phone,
		Title:        task.Title,
		State:        api.TaskState(task.State),
		Origin:       api.TaskOrigin(task.Origin),
		Urgency:      api.StaffTaskUrgency(task.Urgency),
		CreatedBy: api.TaskActor{
			Kind:    api.TaskActorKind(task.CreatedBy.Kind),
			Subject: task.CreatedBy.Subject,
		},
		CreatedAt:               task.CreatedAt,
		Version:                 task.Version,
		UpdatedAt:               task.UpdatedAt,
		RelatedInteractionCount: task.RelatedInteractionCount,
	}
	response.Interactions = make([]api.TaskInteraction, 0, len(task.Interactions))
	for _, interaction := range task.Interactions {
		callID, err := uuid.Parse(interaction.CallID)
		if err != nil {
			return api.Task{}, err
		}
		response.Interactions = append(response.Interactions, api.TaskInteraction{
			CallId: callID, OccurredAt: interaction.OccurredAt,
			Type: api.TaskInteractionType(interaction.Type),
		})
	}
	if task.CallID != "" {
		callID, err := uuid.Parse(task.CallID)
		if err != nil {
			return api.Task{}, err
		}
		response.CallId = &callID
	}
	if len(task.GroupMembers) > 0 {
		members := make([]api.Task, 0, len(task.GroupMembers))
		for _, member := range task.GroupMembers {
			converted, err := taskResponse(member)
			if err != nil {
				return api.Task{}, err
			}
			members = append(members, converted)
		}
		response.GroupMembers = &members
	}
	if task.Category != "" {
		category := api.StaffTaskCategory(task.Category)
		response.Category = &category
	}
	if task.CallerName != "" {
		response.CallerName = &task.CallerName
	}
	if task.SourceCallID != "" {
		response.SourceCallId = &task.SourceCallID
	}
	if task.Preview != "" {
		response.Preview = &task.Preview
	}
	if task.VoicemailDurationSeconds > 0 {
		response.VoicemailDurationSeconds = &task.VoicemailDurationSeconds
	}
	if task.SourceMessage != "" {
		response.SourceMessage = &task.SourceMessage
	}
	if task.RecoveryOutcome != "" {
		outcome := api.TaskRecoveryOutcome(task.RecoveryOutcome)
		response.RecoveryOutcome = &outcome
	}
	if task.MessageID != "" {
		messageID, err := uuid.Parse(task.MessageID)
		if err != nil {
			return api.Task{}, err
		}
		response.MessageId = &messageID
	}
	if task.MessageThreadID != "" {
		threadID, err := uuid.Parse(task.MessageThreadID)
		if err != nil {
			return api.Task{}, err
		}
		response.MessageThreadId = &threadID
	}
	if task.ConversationThreadID != "" {
		threadID, err := uuid.Parse(task.ConversationThreadID)
		if err != nil {
			return api.Task{}, err
		}
		response.ConversationThreadId = &threadID
	}
	if task.AutomaticAcknowledgement != nil {
		acknowledgement := api.TaskAutomaticAcknowledgement{
			State: api.TaskAutomaticAcknowledgementState(
				task.AutomaticAcknowledgement.State,
			),
			UpdatedAt: task.AutomaticAcknowledgement.UpdatedAt,
		}
		if task.AutomaticAcknowledgement.SafeFailureCode != "" {
			acknowledgement.SafeFailureCode = &task.AutomaticAcknowledgement.SafeFailureCode
		}
		if task.AutomaticAcknowledgement.MessageID != "" {
			messageID, err := uuid.Parse(task.AutomaticAcknowledgement.MessageID)
			if err != nil {
				return api.Task{}, err
			}
			acknowledgement.MessageId = &messageID
		}
		response.AutomaticAcknowledgement = &acknowledgement
	}
	if task.CreatedBy.Email != "" {
		email := openapi_types.Email(task.CreatedBy.Email)
		response.CreatedBy.Email = &email
	}
	if task.CompletedBy != nil {
		response.CompletedBy = &api.TaskActor{
			Kind:    api.TaskActorKind(task.CompletedBy.Kind),
			Subject: task.CompletedBy.Subject,
		}
		if task.CompletedBy.Email != "" {
			email := openapi_types.Email(task.CompletedBy.Email)
			response.CompletedBy.Email = &email
		}
	}
	response.CompletedAt = task.CompletedAt
	if task.CloseReason != "" {
		reason := api.TaskCloseReason(task.CloseReason)
		response.CloseReason = &reason
	}
	if task.CallbackCompletion != nil {
		response.CallbackCompletion = &api.TaskCallbackCompletion{}
		if task.CallbackCompletion.CallerEmail != "" {
			email := openapi_types.Email(task.CallbackCompletion.CallerEmail)
			response.CallbackCompletion.CallerEmail = &email
		}
	}
	return response, nil
}

func messageThreadResponse(thread messaging.Thread) (api.MessageThread, error) {
	id, err := uuid.Parse(thread.ID)
	if err != nil {
		return api.MessageThread{}, err
	}
	practiceID, err := uuid.Parse(thread.PracticeID)
	if err != nil {
		return api.MessageThread{}, err
	}
	locationID, err := uuid.Parse(thread.LocationID)
	if err != nil {
		return api.MessageThread{}, err
	}
	response := api.MessageThread{
		Id:              id,
		PracticeId:      practiceID,
		LocationId:      locationID,
		LocationName:    thread.LocationName,
		OfficePhone:     thread.OfficePhone,
		ExternalPhone:   thread.ExternalPhone,
		OutboundBlocked: thread.OutboundBlocked,
		CreatedAt:       thread.CreatedAt,
		UpdatedAt:       thread.UpdatedAt,
	}
	if thread.DisplayName != "" {
		response.DisplayName = &thread.DisplayName
	}
	if thread.NameSource != "" {
		response.NameSource = &thread.NameSource
	}
	return response, nil
}

func messageResponse(message messaging.Message) (api.Message, error) {
	id, err := uuid.Parse(message.ID)
	if err != nil {
		return api.Message{}, err
	}
	thread, err := messageThreadResponse(message.Thread)
	if err != nil {
		return api.Message{}, err
	}
	response := api.Message{
		Id:          id,
		Thread:      thread,
		Direction:   api.MessageDirection(message.Direction),
		Body:        message.Body,
		Sender:      message.Sender,
		Destination: message.Destination,
		Delivery:    visibleDelivery(message.Delivery),
		CreatedAt:   message.CreatedAt,
		UpdatedAt:   message.UpdatedAt,
		Version:     message.Version,
		Attachments: make([]api.MessageAttachment, 0, len(message.Attachments)),
	}
	if message.SafeFailureCode != "" {
		response.SafeFailureCode = &message.SafeFailureCode
	}
	if message.ProviderMessageID != "" {
		response.ProviderMessageId = &message.ProviderMessageID
	}
	if message.TaskID != "" {
		taskID, err := uuid.Parse(message.TaskID)
		if err != nil {
			return api.Message{}, err
		}
		response.TaskId = &taskID
	}
	if message.RetryOfMessageID != "" {
		retryID, err := uuid.Parse(message.RetryOfMessageID)
		if err != nil {
			return api.Message{}, err
		}
		response.RetryOfMessageId = &retryID
	}
	if message.CreatedBy != nil {
		response.CreatedBy = &api.TaskActor{
			Kind:    api.TaskActorKind(message.CreatedBy.Kind),
			Subject: message.CreatedBy.Subject,
		}
		if message.CreatedBy.Email != "" {
			email := openapi_types.Email(message.CreatedBy.Email)
			response.CreatedBy.Email = &email
		}
	}
	for _, attachment := range message.Attachments {
		item, err := messageAttachmentResponse(attachment)
		if err != nil {
			return api.Message{}, err
		}
		response.Attachments = append(response.Attachments, item)
	}
	return response, nil
}

func messageAttachmentResponse(
	attachment messaging.Attachment,
) (api.MessageAttachment, error) {
	id, err := uuid.Parse(attachment.ID)
	if err != nil {
		return api.MessageAttachment{}, err
	}
	response := api.MessageAttachment{
		Id:          id,
		Direction:   api.MessageDirection(attachment.Direction),
		State:       visibleAttachmentState(attachment.State),
		FileName:    attachment.FileName,
		ContentType: api.MessageAttachmentContentType(attachment.ContentType),
		ByteSize:    attachment.ByteSize,
		CreatedAt:   attachment.CreatedAt,
		UpdatedAt:   attachment.UpdatedAt,
	}
	if attachment.MessageID != "" {
		messageID, err := uuid.Parse(attachment.MessageID)
		if err != nil {
			return api.MessageAttachment{}, err
		}
		response.MessageId = &messageID
	}
	return response, nil
}

func visibleAttachmentState(
	state messaging.AttachmentState,
) api.MessageAttachmentState {
	switch state {
	case messaging.AttachmentProcessing:
		return api.Processing
	case messaging.AttachmentStored:
		return api.Stored
	case messaging.AttachmentUnavailable:
		return api.AttachmentUnavailable
	default:
		return api.Pending
	}
}

func conversationTimelineResponse(
	page workspace.TimelinePage,
) (api.ConversationTimelinePage, error) {
	response := api.ConversationTimelinePage{
		Items:      make([]api.ConversationTimelineItem, 0, len(page.Items)),
		NextCursor: page.NextCursor,
	}
	for _, item := range page.Items {
		id, err := uuid.Parse(item.ID)
		if err != nil {
			return api.ConversationTimelinePage{}, err
		}
		converted := api.ConversationTimelineItem{
			Id:         id,
			Type:       api.ConversationTimelineItemType(item.Type),
			OccurredAt: item.OccurredAt,
		}
		if item.TaskActivity != "" {
			activity := api.ConversationTimelineItemTaskActivity(item.TaskActivity)
			converted.TaskActivity = &activity
			if item.TaskActivityDetails != nil {
				converted.TaskActivityDetails = &item.TaskActivityDetails
			}
			if item.TaskActivityActor != nil {
				actor := api.TaskActor{
					Kind:    api.TaskActorKind(item.TaskActivityActor.Kind),
					Subject: item.TaskActivityActor.Subject,
				}
				if item.TaskActivityActor.Email != "" {
					email := openapi_types.Email(item.TaskActivityActor.Email)
					actor.Email = &email
				}
				converted.TaskActivityActor = &actor
			}
		}
		switch item.Type {
		case "CALL_HISTORY":
			entries, err := conversationTimelineResponse(workspace.TimelinePage{Items: item.Entries})
			if err != nil {
				return api.ConversationTimelinePage{}, err
			}
			converted.Entries = &entries.Items
		case "MESSAGE":
			message, err := messageResponse(item.Message)
			if err != nil {
				return api.ConversationTimelinePage{}, err
			}
			converted.Message = &message
		case "TASK":
			task, err := taskResponse(item.Task)
			if err != nil {
				return api.ConversationTimelinePage{}, err
			}
			converted.Task = &task
		case "CALL":
			call, err := callHistoryItemResponse(item.Call)
			if err != nil {
				return api.ConversationTimelinePage{}, err
			}
			converted.Call = &call
		case "AI_INTERACTION":
			aiInteraction, err := aiOutcomeItemResponse(item.AIInteraction)
			if err != nil {
				return api.ConversationTimelinePage{}, err
			}
			converted.AiInteraction = &aiInteraction
		}
		response.Items = append(response.Items, converted)
	}
	return response, nil
}

func visibleDelivery(state messaging.DeliveryState) api.MessageDeliveryState {
	switch state {
	case messaging.DeliverySent:
		return api.MessageDeliveryStateSent
	case messaging.DeliveryDelivered:
		return api.MessageDeliveryStateDelivered
	case messaging.DeliveryFailed:
		return api.MessageDeliveryStateFailed
	case messaging.DeliveryUnknown:
		return api.MessageDeliveryStateStatusUnknown
	default:
		return api.MessageDeliveryStateSending
	}
}

func phoneSummaryResponse(summary workspace.PhoneSummary) (api.PhoneSummary, error) {
	openTasks, err := taskResponses(summary.OpenTasks)
	if err != nil {
		return api.PhoneSummary{}, err
	}
	closedToday, err := taskResponses(summary.ClosedToday)
	if err != nil {
		return api.PhoneSummary{}, err
	}
	return api.PhoneSummary{
		Phone:         summary.Phone,
		DisplayName:   summary.DisplayName,
		Names:         summary.Names,
		OpenTasks:     openTasks,
		OpenTaskCount: summary.OpenTaskCount,
		ClosedToday:   closedToday,
	}, nil
}

func taskResponses(tasks []work.Task) ([]api.Task, error) {
	responses := make([]api.Task, 0, len(tasks))
	for _, task := range tasks {
		response, err := taskResponse(task)
		if err != nil {
			return nil, err
		}
		responses = append(responses, response)
	}
	return responses, nil
}

func patientWorkGroups(groups *[]api.StaffTaskCategory) []work.TaskCategory {
	if groups == nil {
		return nil
	}
	categories := make([]work.TaskCategory, 0, len(*groups))
	for _, group := range *groups {
		categories = append(categories, work.TaskCategory(group))
	}
	return categories
}

func patientWorkPageResponse(page workspace.PatientWorkPage) (api.PatientWorkPage, error) {
	response := api.PatientWorkPage{
		Rows: make([]api.PatientWorkRow, 0, len(page.Rows)),
		Counts: api.PatientWorkCounts{
			All:              page.Counts.All,
			CallBack:         page.Counts.CallBack,
			Texts:            page.Counts.Texts,
			Appointments:     page.Counts.Appointments,
			Unowned:          page.Counts.Unowned,
			HighPriorityOnly: page.Counts.Priority,
		},
		Totals: api.PatientWorkTotals{
			OpenTasks:            page.Totals.OpenTasks,
			Patients:             page.Totals.Patients,
			PatientsOutsideScope: page.Totals.PatientsOutsideScope,
		},
		NextCursor: page.NextCursor,
	}
	for _, row := range page.Rows {
		top, err := taskResponse(row.Top)
		if err != nil {
			return api.PatientWorkPage{}, err
		}
		response.Rows = append(response.Rows, api.PatientWorkRow{
			Phone:        row.Phone,
			DisplayName:  row.DisplayName,
			OpenCount:    row.OpenCount,
			HighPriority: row.HighPriority,
			HasUnowned:   row.HasUnowned,
			ActivityAt:   row.ActivityAt,
			WaitingSince: row.WaitingSince,
			Top:          top,
		})
	}
	return response, nil
}

func taskPageResponse(page work.TaskPage) (api.TaskPage, error) {
	response := api.TaskPage{
		Items:      make([]api.Task, 0, len(page.Items)),
		NextCursor: page.NextCursor,
	}
	if page.Counts != nil {
		categories := page.Counts.Categories
		insurance := categories[work.TaskCategoryInsurance]
		preOp := categories[work.TaskCategoryPreOp]
		postOp := categories[work.TaskCategoryPostOp]
		response.Counts = &api.TaskFolderCounts{
			Tasks:              page.Counts.Tasks,
			Texts:              &page.Counts.Texts,
			CallRecovery:       &page.Counts.CallRecovery,
			AppointmentReviews: &page.Counts.AppointmentReviews,
			Categories: api.TaskCategoryCounts{
				Billing:       categories[work.TaskCategoryBilling],
				Appointments:  categories[work.TaskCategoryAppointments],
				Documentation: categories[work.TaskCategoryDocumentation],
				Optical:       categories[work.TaskCategoryOptical],
				Medication:    categories[work.TaskCategoryMedication],
				Referrals:     categories[work.TaskCategoryReferrals],
				Other:         categories[work.TaskCategoryOther],
				Insurance:     &insurance, PreOp: &preOp, PostOp: &postOp,
			},
		}
	}
	for _, task := range page.Items {
		item, err := taskResponse(task)
		if err != nil {
			return api.TaskPage{}, err
		}
		response.Items = append(response.Items, item)
	}
	return response, nil
}

func callHistoryItemResponse(
	item humancalling.CallHistoryItem,
) (api.CallHistoryItem, error) {
	id, err := uuid.Parse(item.ID)
	if err != nil {
		return api.CallHistoryItem{}, err
	}
	locationID, err := uuid.Parse(item.LocationID)
	if err != nil {
		return api.CallHistoryItem{}, err
	}
	response := api.CallHistoryItem{
		Id:              id,
		Type:            api.CallHistoryItemType(item.Type),
		Direction:       api.CallHistoryItemDirection(item.Direction),
		StartedAt:       item.StartedAt,
		EndedAt:         item.EndedAt,
		DurationSeconds: item.DurationSeconds,
		LocationId:      locationID,
		LocationName:    item.LocationName,
		AnsweredByEmail: item.AnsweredByEmail,
		TransferReason:  item.TransferReason,
		Outcome:         api.CallState(item.Outcome),
	}
	if item.SourceCallID != "" {
		response.SourceCallId = &item.SourceCallID
	}
	if item.PlacedByEmail != "" {
		response.PlacedByEmail = &item.PlacedByEmail
	}
	if item.TaskID != "" {
		taskID, err := uuid.Parse(item.TaskID)
		if err != nil {
			return api.CallHistoryItem{}, err
		}
		response.TaskId = &taskID
		response.TaskTitle = &item.TaskTitle
	}
	if item.VoicemailDurationSeconds > 0 {
		response.VoicemailDurationSeconds = &item.VoicemailDurationSeconds
	}
	return response, nil
}

func operatorTimelineResponse(
	timeline humancalling.OperatorTimeline,
) (api.OperatorCallingTimeline, error) {
	callID, err := uuid.Parse(timeline.CallID)
	if err != nil {
		return api.OperatorCallingTimeline{}, err
	}
	practiceID, err := uuid.Parse(timeline.PracticeID)
	if err != nil {
		return api.OperatorCallingTimeline{}, err
	}
	response := api.OperatorCallingTimeline{
		CallId:     callID,
		PracticeId: practiceID,
		State:      api.CallState(timeline.State),
		Version:    timeline.Version,
		Entries:    make([]api.OperatorCallingTimelineEntry, 0, len(timeline.Entries)),
	}
	for _, entry := range timeline.Entries {
		item := api.OperatorCallingTimelineEntry{
			Kind:            entry.Kind,
			OpaqueReference: entry.OpaqueReference,
			ErrorCode:       entry.ErrorCode,
			CommandAction:   entry.CommandAction,
			CommandState:    entry.CommandState,
			CommandAttempts: entry.CommandAttempts,
			ReceiptState:    entry.ReceiptState,
			AgeSeconds:      entry.AgeSeconds,
			OccurredAt:      entry.OccurredAt,
		}
		if entry.RecoveryReference != "" {
			item.RecoveryReference = &entry.RecoveryReference
		}
		response.Entries = append(response.Entries, item)
	}
	return response, nil
}

func stringValue[T ~string](value *T) string {
	if value == nil {
		return ""
	}
	return string(*value)
}

func stringPointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func rawJSON(value *map[string]interface{}) json.RawMessage {
	if value == nil {
		return nil
	}
	encoded, err := json.Marshal(*value)
	if err != nil {
		return nil
	}
	return encoded
}

func aiInteractionDetailResponse(
	stored interaction.Interaction,
) (api.AIInteractionDetail, error) {
	id, err := uuid.Parse(stored.ID)
	if err != nil {
		return api.AIInteractionDetail{}, err
	}
	practiceID, err := uuid.Parse(stored.PracticeID)
	if err != nil {
		return api.AIInteractionDetail{}, err
	}
	locationID, err := uuid.Parse(stored.LocationID)
	if err != nil {
		return api.AIInteractionDetail{}, err
	}
	appointment := interaction.ProjectAppointmentDetails(stored)
	response := api.AIInteractionDetail{
		Id:                    id,
		PracticeId:            practiceID,
		LocationId:            locationID,
		LocationName:          stored.LocationName,
		SourceCallId:          stored.SourceCallID,
		Phone:                 stored.Phone,
		OfficePhone:           stored.OfficePhone,
		ExternalPatientId:     stringPointer(stored.ExternalPatientID),
		StartedAt:             stored.StartedAt,
		EndedAt:               stored.EndedAt,
		Status:                api.AIInteractionCallStatus(stored.Status),
		Summary:               stringPointer(stored.Summary),
		AppointmentOutcome:    api.AIAppointmentOutcome(stored.AppointmentOutcome),
		Appointment:           aiAppointmentFactsResponse(appointment.Appointment),
		AppointmentOccurredAt: stored.AppointmentOccurredAt,
		OldAppointmentId:      stringPointer(stored.OldAppointmentID),
		NewAppointmentId:      stringPointer(stored.NewAppointmentID),
		BookingResult:         jsonMap(stored.BookingResult),
		CancellationResult:    jsonMap(stored.CancellationResult),
		CreatedAt:             stored.CreatedAt,
		UpdatedAt:             stored.UpdatedAt,
	}
	if appointment.PreviousAppointment != nil {
		previous := aiAppointmentFactsResponse(*appointment.PreviousAppointment)
		response.PreviousAppointment = &previous
	}
	if stored.AppointmentAction != "" {
		action := api.AIAppointmentAction(stored.AppointmentAction)
		response.AppointmentAction = &action
	}
	return response, nil
}

func aiAppointmentFactsResponse(
	facts interaction.AppointmentFacts,
) api.AIAppointmentFacts {
	return api.AIAppointmentFacts{
		AppointmentDate:     stringPointer(facts.AppointmentDate),
		AppointmentId:       stringPointer(facts.AppointmentID),
		AppointmentTime:     stringPointer(facts.AppointmentTime),
		AppointmentTypeName: stringPointer(facts.AppointmentTypeName),
		CareLane:            stringPointer(facts.CareLane),
		LocationName:        stringPointer(facts.LocationName),
		PatientName:         stringPointer(facts.PatientName),
		ProviderName:        stringPointer(facts.ProviderName),
		StartDatetime:       stringPointer(facts.StartDatetime),
	}
}

func aiOutcomeItemResponse(
	item interaction.OutcomeItem,
) (api.AIOutcomeItem, error) {
	id, err := uuid.Parse(item.ID)
	if err != nil {
		return api.AIOutcomeItem{}, err
	}
	locationID, err := uuid.Parse(item.LocationID)
	if err != nil {
		return api.AIOutcomeItem{}, err
	}
	response := api.AIOutcomeItem{
		Id:                    id,
		LocationId:            locationID,
		LocationName:          item.LocationName,
		SourceCallId:          item.SourceCallID,
		Phone:                 item.Phone,
		ExternalPatientId:     stringPointer(item.ExternalPatientID),
		StartedAt:             item.StartedAt,
		EndedAt:               item.EndedAt,
		Status:                api.AIInteractionCallStatus(item.Status),
		Summary:               stringPointer(item.Summary),
		AppointmentOutcome:    api.AIAppointmentOutcome(item.AppointmentOutcome),
		AppointmentOccurredAt: item.AppointmentOccurredAt,
		OldAppointmentId:      stringPointer(item.OldAppointmentID),
		NewAppointmentId:      stringPointer(item.NewAppointmentID),
		Resolved:              item.Resolved,
	}
	return response, nil
}

func operatorAIAnalyticsPageResponse(
	page interaction.AnalyticsPage,
) (api.OperatorAIAnalyticsPage, error) {
	response := api.OperatorAIAnalyticsPage{
		Calls:      make([]api.OperatorAICallAnalytics, 0, len(page.Calls)),
		NextCursor: page.NextCursor,
	}
	if page.Summary != nil {
		pendingIssues, err := operatorAICallIssuesResponse(page.PendingIssues)
		if err != nil {
			return api.OperatorAIAnalyticsPage{}, err
		}
		response.PendingIssues = pendingIssues
		response.Summary = &api.OperatorAIAnalyticsSummary{
			Judges:            analyticsJudgesResponse(page.Summary.Judges),
			Distributions:     analyticsDistributionsResponse(page.Summary.Distributions),
			Daily:             make([]api.OperatorAIAnalyticsDay, 0, len(page.Summary.Daily)),
			Diagnostics:       analyticsDiagnosticsResponse(page.Summary.Diagnostics),
			TotalCalls:        page.Summary.TotalCalls,
			TotalCallMinutes:  page.Summary.TotalCallMinutes,
			BookingCount:      page.Summary.BookingCount,
			CancellationCount: page.Summary.CancellationCount,
			RescheduleCount:   page.Summary.RescheduleCount,
			TransferCount:     page.Summary.TransferCount,
			TransferRate:      page.Summary.TransferRate,
			ToolCallCount:     page.Summary.ToolCallCount,
			ToolErrorCount:    page.Summary.ToolErrorCount,
			ToolFailureRate:   page.Summary.ToolFailureRate,
		}
		for _, day := range page.Summary.Daily {
			response.Summary.Daily = append(response.Summary.Daily, api.OperatorAIAnalyticsDay{BookingCount: &day.BookingCount, CancellationCount: &day.CancellationCount, RescheduleCount: &day.RescheduleCount, ToolCallCount: &day.ToolCallCount, ToolErrorCount: &day.ToolErrorCount, NewPatientIntentCalls: day.NewPatientIntentCalls, NewPatientIntentBookings: day.NewPatientIntentBookings, ExistingPatientIntentCalls: day.ExistingPatientIntentCalls, ExistingPatientIntentBookings: day.ExistingPatientIntentBookings, Date: day.Date, TotalCalls: day.TotalCalls, CallMinutes: day.CallMinutes, TransferCount: day.TransferCount, TransferRate: day.TransferRate})
		}
	}
	for _, call := range page.Calls {
		id, err := uuid.Parse(call.ID)
		if err != nil {
			return api.OperatorAIAnalyticsPage{}, err
		}
		locationID, err := uuid.Parse(call.LocationID)
		if err != nil {
			return api.OperatorAIAnalyticsPage{}, err
		}
		response.Calls = append(response.Calls, api.OperatorAICallAnalytics{
			Intent:              (*api.CallIntent)(call.Intent),
			Outcome:             (*api.CallOutcome)(call.Outcome),
			LabelingStatus:      (*api.CallLabelingStatus)(call.LabelingStatus),
			Id:                  id,
			ReviewReasons:       &call.ReviewReasons,
			LocationId:          locationID,
			LocationName:        call.LocationName,
			SourceCallId:        call.SourceCallID,
			Phone:               call.Phone,
			StartedAt:           call.StartedAt,
			EndedAt:             call.EndedAt,
			Status:              api.AIInteractionCallStatus(call.Status),
			DurationSeconds:     call.DurationSeconds,
			P50SttMs:            call.P50SttMs,
			P50TtftMs:           call.P50TtftMs,
			P50TtsTtfbMs:        call.P50TtsTtfbMs,
			P50TotalLatencyMs:   call.P50TotalLatencyMs,
			ToolCallCount:       call.ToolCallCount,
			ToolErrorCount:      call.ToolErrorCount,
			ToolActions:         call.ToolActions,
			Transferred:         call.Transferred,
			TranscriptAvailable: call.TranscriptAvailable,
		})
	}
	return response, nil
}

func operatorAIInteractionAnalyticsResponse(
	detail interaction.OperatorAnalyticsDetail,
) (api.OperatorAIInteractionAnalytics, error) {
	base, err := aiInteractionDetailResponse(detail.Interaction)
	if err != nil {
		return api.OperatorAIInteractionAnalytics{}, err
	}
	var closeout map[string]json.RawMessage
	_ = json.Unmarshal(detail.Interaction.CloseoutPayload, &closeout)
	evaluation := jsonMap(closeout["evaluation"])
	if evaluation != nil {
		delete(*evaluation, "classification")
	}
	response := api.OperatorAIInteractionAnalytics{
		Intent:                (*api.CallIntent)(detail.Intent),
		Outcome:               (*api.CallOutcome)(detail.Outcome),
		LabelingStatus:        (*api.CallLabelingStatus)(detail.LabelingStatus),
		Evaluation:            evaluation,
		Id:                    base.Id,
		PracticeId:            base.PracticeId,
		LocationId:            base.LocationId,
		LocationName:          base.LocationName,
		SourceCallId:          base.SourceCallId,
		Phone:                 base.Phone,
		OfficePhone:           base.OfficePhone,
		ExternalPatientId:     base.ExternalPatientId,
		StartedAt:             base.StartedAt,
		EndedAt:               base.EndedAt,
		Status:                base.Status,
		Summary:               base.Summary,
		AppointmentOutcome:    base.AppointmentOutcome,
		Appointment:           base.Appointment,
		PreviousAppointment:   base.PreviousAppointment,
		AppointmentOccurredAt: base.AppointmentOccurredAt,
		OldAppointmentId:      base.OldAppointmentId,
		NewAppointmentId:      base.NewAppointmentId,
		BookingResult:         base.BookingResult,
		CancellationResult:    base.CancellationResult,
		CreatedAt:             base.CreatedAt,
		UpdatedAt:             base.UpdatedAt,
		P50SttMs:              detail.P50SttMs,
		P50TtftMs:             detail.P50TtftMs,
		P50TtsTtfbMs:          detail.P50TtsTtfbMs,
		P50TotalLatencyMs:     detail.P50TotalLatencyMs,
		Timeline:              make([]api.OperatorAITimelineItem, 0, len(detail.Timeline)),
		ToolExecutions:        make([]api.OperatorAIToolExecution, 0, len(detail.ToolExecutions)),
		Scorecard:             make([]api.AgentCallVerdict, 0, len(detail.Scorecard)),
		CheckResult:           api.CallCheckResult(detail.CheckResult),
	}
	for _, verdict := range detail.Scorecard {
		response.Scorecard = append(response.Scorecard, api.AgentCallVerdict{
			Question: verdict.Question,
			Code:     verdict.Code,
			Prompt:   verdict.Prompt,
			Answer:   api.AgentCallVerdictAnswer(verdict.Answer),
		})
	}
	if detail.LegacyScorecard != nil {
		checks := make([]api.OperatorAILegacyScorecardCheck, 0, len(detail.LegacyScorecard))
		for _, check := range detail.LegacyScorecard {
			checks = append(checks, api.OperatorAILegacyScorecardCheck{Check: check.Check, NeedsReview: check.NeedsReview})
		}
		response.LegacyScorecard = &checks
	}
	for _, item := range detail.Timeline {
		payload := item.Payload
		response.Timeline = append(response.Timeline, api.OperatorAITimelineItem{
			ItemId:         stringPointer(item.ItemID),
			DurationMs:     item.DurationMs,
			Kind:           api.OperatorAITimelineKind(item.Kind),
			OccurredAt:     item.OccurredAt,
			Text:           stringPointer(item.Text),
			Name:           stringPointer(item.Name),
			CallId:         stringPointer(item.CallID),
			Payload:        mapPointer(payload),
			Error:          stringPointer(item.Error),
			SttMs:          item.SttMs,
			TtftMs:         item.TtftMs,
			TtsTtfbMs:      item.TtsTtfbMs,
			TotalLatencyMs: item.TotalLatencyMs,
		})
	}
	for _, execution := range detail.ToolExecutions {
		middlewareRequests, err := operatorMiddlewareRequests(execution.MiddlewareRequests)
		if err != nil {
			return api.OperatorAIInteractionAnalytics{}, err
		}
		response.ToolExecutions = append(response.ToolExecutions, api.OperatorAIToolExecution{
			MiddlewareRequests: middlewareRequests,
			DurationMs:         execution.DurationMs,
			CallId:             execution.CallID,
			Name:               execution.Name,
			OccurredAt:         execution.OccurredAt,
			Status:             api.OperatorAIToolExecutionStatus(execution.Status),
			OutputClass:        stringPointer(execution.OutputClass),
			DomainOutcome:      stringPointer(execution.DomainOutcome),
			DomainStatus:       optionalOperatorAIToolDomainStatus(execution.DomainStatus),
			TaskId:             stringPointer(execution.TaskID),
		})
	}
	if detail.Issue != nil {
		issue, err := operatorAICallIssueResponse(*detail.Issue)
		if err != nil {
			return api.OperatorAIInteractionAnalytics{}, err
		}
		response.Issue = &issue
	}
	return response, nil
}

func optionalOperatorAIToolDomainStatus(value string) *api.OperatorAIToolExecutionDomainStatus {
	if value == "" {
		return nil
	}
	status := api.OperatorAIToolExecutionDomainStatus(value)
	return &status
}

func mapPointer(value map[string]any) *map[string]interface{} {
	if value == nil {
		return nil
	}
	converted := map[string]interface{}(value)
	return &converted
}

func jsonMap(value json.RawMessage) *map[string]interface{} {
	if len(value) == 0 {
		return nil
	}
	decoded := map[string]interface{}{}
	decoder := json.NewDecoder(bytes.NewReader(value))
	decoder.UseNumber()
	if decoder.Decode(&decoded) != nil {
		return nil
	}
	return &decoded
}

func uuidString(value *openapi_types.UUID) string {
	if value == nil {
		return ""
	}
	return value.String()
}

func parseUUIDs(values []string) ([]openapi_types.UUID, error) {
	parsed := make([]openapi_types.UUID, 0, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, id)
	}
	return parsed, nil
}

func intValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

var _ IdentityAuthenticator = (*authn.JWKSAuthenticator)(nil)

func (server *Server) ReadBlockedSender(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.BlockedSenderReadRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	blocked, err := server.messaging.SenderBlocked(ctx, identity, body.PracticeId.String(), body.Phone)
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, api.BlockedSender{Blocked: blocked})
}

func (server *Server) SetBlockedSender(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.BlockedSenderSetRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	blocked, err := server.messaging.SetSenderBlocked(ctx, messaging.BlockSenderCommand{
		Identity:   identity,
		PracticeID: body.PracticeId.String(),
		LocationID: body.LocationId.String(),
		Phone:      body.Phone,
		Blocked:    body.Blocked,
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, api.BlockedSender{Blocked: blocked})
}

func (server *Server) CompletePatientTasks(w http.ResponseWriter, r *http.Request) {
	identity, ok := server.portalIdentity(w, r)
	if !ok {
		return
	}
	var body api.CompletePatientTasksRequest
	if !server.decodeJSON(w, r, &body) {
		return
	}
	tasks := make([]work.ReviewedTask, 0, len(body.Tasks))
	for _, task := range body.Tasks {
		tasks = append(tasks, work.ReviewedTask{ID: task.Id.String(), ExpectedVersion: task.ExpectedVersion})
	}
	ctx, cancel := server.requestContext(r)
	defer cancel()
	closed, err := server.work.CompletePatientTasks(ctx, work.CompletePatientTasksCommand{
		Identity: identity,
		Phone:    body.Phone,
		Tasks:    tasks,
		Reason:   staffCloseReason(body.Reason),
	})
	if err != nil {
		server.writeDomainError(w, r, err)
		return
	}
	server.writeJSON(w, http.StatusOK, api.CompletePatientTasksResult{Closed: closed})
}
