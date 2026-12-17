package messaging

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/contactcontext"
	"github.com/chasef07/acuity_product/backend/internal/observability"
	productpostgres "github.com/chasef07/acuity_product/backend/internal/postgres"
	"github.com/chasef07/acuity_product/backend/internal/telnyxapi"
	"github.com/chasef07/acuity_product/backend/internal/work"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/team-telnyx/telnyx-go/v4"
)

type Direction string

const (
	DirectionInbound  Direction = "INBOUND"
	DirectionOutbound Direction = "OUTBOUND"
)

type DeliveryState string

const (
	DeliverySending   DeliveryState = "SENDING"
	DeliverySent      DeliveryState = "SENT"
	DeliveryDelivered DeliveryState = "DELIVERED"
	DeliveryFailed    DeliveryState = "FAILED"
	DeliveryUnknown   DeliveryState = "UNKNOWN"
)

type MessageCreateStatus string

const (
	MessageCreated   MessageCreateStatus = "created"
	MessageDuplicate MessageCreateStatus = "duplicate"
)

const automaticTaskAcknowledgementCopy = "We received your request and shared it with our office team. Someone will follow up with you soon. Reply STOP to opt out."

const automaticTaskAcknowledgementActor = "task-acknowledgement"

const automaticTaskAcknowledgementConfigurationRetryDelay = time.Minute
const automaticTaskAcknowledgementMaxAge = 5 * time.Minute

const reviewStartsAtProjectionWhenTextDelayed = time.Hour

const providerTemporaryRetryDelay = 15 * time.Second
const providerTemporaryRetryWindow = 5 * time.Minute
const providerResultWriteTimeout = 5 * time.Second

var (
	ErrDenied                 = errors.New("messaging access denied")
	ErrInvalidInput           = errors.New("invalid messaging input")
	ErrConflict               = errors.New("messaging conflict")
	ErrBlocked                = errors.New("messaging destination is opted out")
	ErrAmbiguous              = errors.New("messaging provider effect is ambiguous")
	ErrRejected               = errors.New("messaging provider rejected the command")
	ErrTemporary              = errors.New("messaging provider is temporarily unavailable")
	errUnmatchedProviderEvent = errors.New("unmatched messaging provider event")
)

func messagingAccessError(err error) error {
	if errors.Is(err, access.ErrDenied) {
		return ErrDenied
	}
	return fmt.Errorf("check messaging access: %w", err)
}

var idempotencyKey = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,199}$`)

type Thread struct {
	ID              string
	PracticeID      string
	LocationID      string
	LocationName    string
	OfficePhone     string
	ExternalPhone   string
	DisplayName     string
	NameSource      string
	OutboundBlocked bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type Message struct {
	ID                string
	Thread            Thread
	Direction         Direction
	Body              string
	Sender            string
	Destination       string
	Delivery          DeliveryState
	SafeFailureCode   string
	ProviderMessageID string
	TaskID            string
	RetryOfMessageID  string
	Attachments       []Attachment
	CreatedBy         *ActorSnapshot
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Version           int64
}

type ActorSnapshot struct {
	Kind    access.ActorKind
	Subject string
	Email   string
}

type CreateFollowUpTaskCommand struct {
	Identity  access.Identity
	MessageID string
	Title     string
}

type SendCommand struct {
	Identity                  access.Identity
	PracticeID                string
	LocationID                string
	ThreadID                  string
	Destination               string
	Body                      string
	TaskID                    string
	AttachmentID              string
	RetryOfMessageID          string
	DuplicateRiskAcknowledged bool
	IdempotencyKey            string
}

type SendAgainCommand struct {
	Identity                  access.Identity
	MessageID                 string
	IdempotencyKey            string
	DuplicateRiskAcknowledged bool
}

type LocationProvision struct {
	PracticeKey        string
	LocationKey        string
	Sender             string
	MessagingProfileID string
	Active             *bool
}

type ProviderCommand struct {
	ID                 string
	MessageID          string
	Sender             string
	Destination        string
	Body               string
	MediaURL           string
	CallbackToken      string
	MessagingProfileID string
}

type ProviderResult struct {
	MessageID string
	State     DeliveryState
}

type WebhookReceipt struct {
	EventID   string
	Duplicate bool
}

type Provider interface {
	Send(context.Context, ProviderCommand) (ProviderResult, error)
	Reconcile(context.Context, string) (ProviderResult, error)
}

type Config struct {
	WebhookPublicKeys  [][]byte
	AttachmentStore    AttachmentObjectStore
	MediaPublicBaseURL string
	MediaSigningKey    []byte
	MediaURLTTL        time.Duration
	HTTPClient         *http.Client
	Observer           observability.Observer
}

type Module struct {
	database productpostgres.Database
	access   *access.Module
	work     *work.Module
	provider Provider
	config   Config
	now      func() time.Time
}

func New(
	database productpostgres.Database,
	accessModule *access.Module,
	workModule *work.Module,
	provider Provider,
	config Config,
	now func() time.Time,
) *Module {
	if now == nil {
		now = time.Now
	}
	if config.MediaURLTTL == 0 {
		config.MediaURLTTL = 10 * time.Minute
	}
	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &Module{
		database: database,
		access:   accessModule,
		work:     workModule,
		provider: provider,
		config:   config,
		now:      now,
	}
}

func (m *Module) Provision(
	ctx context.Context,
	input []LocationProvision,
) error {
	if m.database == nil {
		return ErrInvalidInput
	}
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin Messaging provisioning: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := m.ProvisionInTx(ctx, tx, input); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit Messaging provisioning: %w", err)
	}
	return nil
}

func (m *Module) ProvisionInTx(
	ctx context.Context,
	tx pgx.Tx,
	input []LocationProvision,
) error {
	if tx == nil {
		return ErrInvalidInput
	}
	for _, configured := range input {
		configured.PracticeKey = strings.TrimSpace(configured.PracticeKey)
		configured.LocationKey = strings.TrimSpace(configured.LocationKey)
		var err error
		configured.Sender, err = normalizePhone(configured.Sender)
		configured.MessagingProfileID = strings.TrimSpace(
			configured.MessagingProfileID,
		)
		if err != nil ||
			configured.PracticeKey == "" ||
			configured.LocationKey == "" ||
			configured.MessagingProfileID == "" ||
			len(configured.MessagingProfileID) > 255 {
			return ErrInvalidInput
		}
		active := true
		if configured.Active != nil {
			active = *configured.Active
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO messaging_location_configurations (
				practice_id,
				location_id,
				sender,
				messaging_profile_id,
				active,
				updated_at
			)
			SELECT
				practice.id,
				location.id,
				$3,
				$4,
				$5,
				$6
			FROM access_practices practice
			JOIN access_locations location
				ON location.practice_id = practice.id
			WHERE practice.provisioning_key = $1
				AND location.provisioning_key = $2
			ON CONFLICT (practice_id, location_id)
			DO UPDATE SET
				sender = EXCLUDED.sender,
				messaging_profile_id = EXCLUDED.messaging_profile_id,
				active = EXCLUDED.active,
				updated_at = EXCLUDED.updated_at
		`, configured.PracticeKey, configured.LocationKey, configured.Sender,
			configured.MessagingProfileID, active, m.now())
		if err != nil {
			return fmt.Errorf("provision Location texting configuration: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf(
				"%w: unknown practice or location provisioning key",
				ErrInvalidInput,
			)
		}
	}
	return nil
}

func (m *Module) Send(
	ctx context.Context,
	command SendCommand,
) (Message, MessageCreateStatus, error) {
	message, status, err := m.send(ctx, command)
	if err != nil {
		return Message{}, "", err
	}
	message, err = m.withSender(ctx, message)
	if err != nil {
		return Message{}, "", err
	}
	return message, status, nil
}

func (m *Module) withSender(ctx context.Context, message Message) (Message, error) {
	if message.CreatedBy == nil || message.CreatedBy.Kind != access.ActorHuman {
		return message, nil
	}
	emails, err := m.access.ReadSubjectEmails(
		ctx, message.Thread.PracticeID, []string{message.CreatedBy.Subject},
	)
	if err != nil {
		return Message{}, fmt.Errorf("read Message sender: %w", err)
	}
	sender := *message.CreatedBy
	sender.Email = emails[sender.Subject]
	message.CreatedBy = &sender
	return message, nil
}

func (m *Module) send(
	ctx context.Context,
	command SendCommand,
) (Message, MessageCreateStatus, error) {
	normalizeSendCommand(&command)
	if m.database == nil ||
		m.access == nil ||
		strings.TrimSpace(command.Identity.Subject) == "" ||
		strings.TrimSpace(command.PracticeID) == "" ||
		strings.TrimSpace(command.LocationID) == "" ||
		!idempotencyKey.MatchString(command.IdempotencyKey) ||
		(command.Body == "" && command.AttachmentID == "") ||
		utf8.RuneCountInString(command.Body) > 1600 {
		return Message{}, "", ErrInvalidInput
	}
	if command.AttachmentID != "" && uuid.Validate(command.AttachmentID) != nil {
		return Message{}, "", ErrInvalidInput
	}
	if command.RetryOfMessageID != "" &&
		uuid.Validate(command.RetryOfMessageID) != nil {
		return Message{}, "", ErrInvalidInput
	}
	if command.ThreadID == "" {
		destination, err := normalizePhone(command.Destination)
		if err != nil {
			return Message{}, "", ErrInvalidInput
		}
		command.Destination = destination
	} else if command.Destination != "" {
		destination, err := normalizePhone(command.Destination)
		if err != nil {
			return Message{}, "", ErrInvalidInput
		}
		command.Destination = destination
	}

	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Message{}, "", fmt.Errorf("begin Message send: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(
			hashtextextended($1, 0)
				# hashtextextended($2, 1)
				# hashtextextended($3, 2)
		)
	`, command.PracticeID, command.Identity.Subject,
		command.IdempotencyKey,
	); err != nil {
		return Message{}, "", fmt.Errorf("lock Message idempotency key: %w", err)
	}
	authorization, err := m.access.LockMutationAuthorization(
		ctx,
		tx,
		command.Identity,
		command.PracticeID,
		command.LocationID,
	)
	if err != nil {
		return Message{}, "", messagingAccessError(err)
	}
	var originalAttachmentFileName, originalAttachmentType string
	var originalAttachmentBytes int
	if command.RetryOfMessageID != "" {
		var originalThreadID, originalBody, originalDestination, originalTaskID string
		var originalPracticeID, originalLocationID string
		var originalDelivery DeliveryState
		var originalAttachmentID string
		if err := tx.QueryRow(ctx, `
			SELECT
				message.thread_id::text,
				message.practice_id::text,
				message.location_id::text,
				COALESCE(message.body, ''),
				message.destination,
				COALESCE(message.task_id::text, ''),
				message.delivery_state,
				COALESCE(attachment.id::text, ''),
				COALESCE(attachment.file_name, ''),
				COALESCE(attachment.content_type, ''),
				COALESCE(attachment.byte_size, 0)
			FROM messaging_messages message
			LEFT JOIN messaging_attachments attachment
				ON attachment.message_id = message.id
			WHERE message.id = $1
			FOR UPDATE OF message
		`, command.RetryOfMessageID).Scan(
			&originalThreadID,
			&originalPracticeID,
			&originalLocationID,
			&originalBody,
			&originalDestination,
			&originalTaskID,
			&originalDelivery,
			&originalAttachmentID,
			&originalAttachmentFileName,
			&originalAttachmentType,
			&originalAttachmentBytes,
		); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return Message{}, "", ErrDenied
			}
			return Message{}, "", fmt.Errorf("lock original Message attempt: %w", err)
		}
		if originalPracticeID != command.PracticeID ||
			originalLocationID != command.LocationID ||
			command.ThreadID != originalThreadID ||
			command.Destination != originalDestination ||
			command.Body != originalBody ||
			command.TaskID != originalTaskID ||
			(originalAttachmentID == "") != (command.AttachmentID == "") {
			return Message{}, "", ErrConflict
		}
		if originalDelivery != DeliveryFailed &&
			(originalDelivery != DeliveryUnknown ||
				!command.DuplicateRiskAcknowledged) {
			return Message{}, "", ErrConflict
		}
		existing, err := loadNewAttempt(ctx, tx, originalThreadID, command.RetryOfMessageID)
		if err == nil {
			if err := tx.Commit(ctx); err != nil {
				return Message{}, "", fmt.Errorf("commit existing Message new attempt: %w", err)
			}
			return existing, MessageDuplicate, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Message{}, "", err
		}
	}
	var sender, profileID string
	if err := tx.QueryRow(ctx, `
		SELECT sender, messaging_profile_id
		FROM messaging_location_configurations
		WHERE practice_id = $1
			AND location_id = $2
			AND active
		FOR SHARE
	`, command.PracticeID, command.LocationID).Scan(
		&sender,
		&profileID,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Message{}, "", ErrConflict
		}
		return Message{}, "", fmt.Errorf("load Location texting configuration: %w", err)
	}

	var thread Thread
	if command.ThreadID != "" {
		thread, err = loadThread(ctx, tx, command.ThreadID)
		if errors.Is(err, pgx.ErrNoRows) {
			return Message{}, "", ErrDenied
		}
		if err != nil {
			return Message{}, "", err
		}
		if thread.PracticeID != command.PracticeID ||
			thread.LocationID != command.LocationID ||
			thread.OfficePhone != sender ||
			(command.Destination != "" &&
				command.Destination != thread.ExternalPhone) {
			return Message{}, "", ErrConflict
		}
		command.Destination = thread.ExternalPhone
	}
	fingerprint, err := sendFingerprint(command)
	if err != nil {
		return Message{}, "", err
	}
	replayed, existingFingerprint, err := loadMessageByIdempotency(
		ctx,
		tx,
		command.PracticeID,
		command.Identity.Subject,
		command.IdempotencyKey,
	)
	if err == nil {
		if !bytes.Equal(existingFingerprint, fingerprint[:]) {
			return Message{}, "", ErrConflict
		}
		if err := tx.Commit(ctx); err != nil {
			return Message{}, "", fmt.Errorf("commit Message replay: %w", err)
		}
		return replayed, MessageDuplicate, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Message{}, "", err
	}

	now := m.now()
	if thread.ID == "" {
		thread, err = findOrCreateMessageThread(
			ctx,
			tx,
			command.PracticeID,
			command.LocationID,
			sender,
			command.Destination,
			now,
		)
		if err != nil {
			return Message{}, "", fmt.Errorf("find or create Message Thread: %w", err)
		}
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE messaging_threads
			SET updated_at = GREATEST(updated_at, $2)
			WHERE id = $1
		`, thread.ID, now); err != nil {
			return Message{}, "", fmt.Errorf("advance Message Thread: %w", err)
		}
		thread.UpdatedAt = now
	}
	thread.LocationName = authorization.ActiveLocation.Name
	if thread.OutboundBlocked {
		return Message{}, "", ErrBlocked
	}
	if command.TaskID != "" {
		if m.work == nil {
			return Message{}, "", ErrInvalidInput
		}
		if _, err := m.work.LockOpenMessageTask(
			ctx,
			tx,
			command.TaskID,
			command.PracticeID,
			command.LocationID,
			thread.ID,
			thread.ExternalPhone,
		); err != nil {
			if errors.Is(err, work.ErrConflict) {
				return Message{}, "", ErrConflict
			}
			if errors.Is(err, work.ErrDenied) {
				return Message{}, "", ErrDenied
			}
			return Message{}, "", err
		}
	}
	var attachment *Attachment
	if command.AttachmentID != "" {
		if m.config.AttachmentStore == nil {
			return Message{}, "", ErrInvalidInput
		}
		var pending Attachment
		var attachmentPracticeID, attachmentLocationID, actorSubject string
		var expiresAt *time.Time
		if err := tx.QueryRow(ctx, `
			SELECT
				id::text,
				practice_id::text,
				location_id::text,
				direction,
				state,
				actor_subject,
				file_name,
				content_type,
				byte_size,
				expires_at,
				created_at,
				updated_at
			FROM messaging_attachments
			WHERE id = $1
			FOR UPDATE
		`, command.AttachmentID).Scan(
			&pending.ID,
			&attachmentPracticeID,
			&attachmentLocationID,
			&pending.Direction,
			&pending.State,
			&actorSubject,
			&pending.FileName,
			&pending.ContentType,
			&pending.ByteSize,
			&expiresAt,
			&pending.CreatedAt,
			&pending.UpdatedAt,
		); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return Message{}, "", ErrConflict
			}
			return Message{}, "", fmt.Errorf("lock pending attachment: %w", err)
		}
		if pending.Direction != DirectionOutbound ||
			pending.State != AttachmentPending ||
			attachmentPracticeID != command.PracticeID ||
			attachmentLocationID != command.LocationID ||
			actorSubject != command.Identity.Subject ||
			expiresAt == nil ||
			!expiresAt.After(m.now()) {
			return Message{}, "", ErrConflict
		}
		if command.RetryOfMessageID != "" &&
			(pending.FileName != originalAttachmentFileName ||
				pending.ContentType != originalAttachmentType ||
				pending.ByteSize != originalAttachmentBytes) {
			return Message{}, "", ErrConflict
		}
		attachment = &pending
	}

	messageID, err := insertOutboundMessage(ctx, tx, outboundMessageInput{
		ThreadID:         thread.ID,
		PracticeID:       command.PracticeID,
		LocationID:       command.LocationID,
		Body:             command.Body,
		Sender:           sender,
		Destination:      command.Destination,
		Delivery:         DeliverySending,
		TaskID:           command.TaskID,
		RetryOfMessageID: command.RetryOfMessageID,
		CreatorKind:      access.ActorHuman,
		CreatorSubject:   command.Identity.Subject,
		CreatedAt:        now,
	})
	if err != nil {
		return Message{}, "", fmt.Errorf("commit outbound Message: %w", err)
	}
	if m.work == nil {
		return Message{}, "", errors.New("work module is required for staff text replies")
	}
	if err := m.work.CaptureTextReply(ctx, tx, thread.ID, messageID, authorization.Actor); err != nil {
		return Message{}, "", err
	}
	if attachment != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE messaging_attachments
			SET
				message_id = $2,
				state = 'STORED',
				expires_at = NULL,
				updated_at = $3
			WHERE id = $1
				AND state = 'PENDING'
				AND message_id IS NULL
		`, attachment.ID, messageID, now); err != nil {
			return Message{}, "", fmt.Errorf("consume pending attachment: %w", err)
		}
		attachment.MessageID = messageID
		attachment.State = AttachmentStored
		attachment.UpdatedAt = now
	}
	callbackToken, err := newOpaqueToken()
	if err != nil {
		return Message{}, "", err
	}
	if err := insertMessageProviderCommand(ctx, tx, messageProviderCommandInput{
		MessageID:          messageID,
		PracticeID:         command.PracticeID,
		LocationID:         command.LocationID,
		ActorSubject:       command.Identity.Subject,
		IdempotencyKey:     command.IdempotencyKey,
		InputFingerprint:   fingerprint[:],
		CallbackToken:      callbackToken,
		MessagingProfileID: profileID,
		CreatedAt:          now,
	}); err != nil {
		return Message{}, "", fmt.Errorf("commit Message provider command: %w", err)
	}
	if err := m.access.AuditOperatorMutation(
		ctx,
		tx,
		authorization,
		access.OperatorMutationAudit{
			Action:          "message.sent",
			ResourceType:    "message",
			ResourceID:      messageID,
			ResourceVersion: 1,
			OccurredAt:      now,
		},
	); err != nil {
		return Message{}, "", err
	}
	if _, err := m.access.RecordWorkspaceChange(
		ctx,
		tx,
		command.PracticeID,
	); err != nil {
		return Message{}, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return Message{}, "", fmt.Errorf("commit Message send: %w", err)
	}
	var attachments []Attachment
	if attachment != nil {
		attachments = append(attachments, *attachment)
	}
	return Message{
		ID:               messageID,
		Thread:           thread,
		Direction:        DirectionOutbound,
		Body:             command.Body,
		Sender:           sender,
		Destination:      command.Destination,
		Delivery:         DeliverySending,
		TaskID:           command.TaskID,
		RetryOfMessageID: command.RetryOfMessageID,
		Attachments:      attachments,
		CreatedBy: &ActorSnapshot{
			Kind: access.ActorHuman, Subject: command.Identity.Subject,
		},
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
	}, MessageCreated, nil
}

type outboundMessageInput struct {
	ThreadID         string
	PracticeID       string
	LocationID       string
	Body             string
	Sender           string
	Destination      string
	Delivery         DeliveryState
	FailureCode      string
	TaskID           string
	RetryOfMessageID string
	CreatorKind      access.ActorKind
	CreatorSubject   string
	CreatedAt        time.Time
}

type messageProviderCommandInput struct {
	MessageID          string
	PracticeID         string
	LocationID         string
	ActorSubject       string
	IdempotencyKey     string
	InputFingerprint   []byte
	CallbackToken      string
	MessagingProfileID string
	CreatedAt          time.Time
}

func findOrCreateMessageThread(
	ctx context.Context,
	tx pgx.Tx,
	practiceID string,
	locationID string,
	sender string,
	destination string,
	now time.Time,
) (Thread, error) {
	var thread Thread
	err := tx.QueryRow(ctx, `
		INSERT INTO messaging_threads (
			practice_id,
			location_id,
			office_phone,
			external_phone,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $5)
		ON CONFLICT (practice_id, location_id, office_phone, external_phone)
		DO UPDATE SET updated_at = GREATEST(messaging_threads.updated_at, EXCLUDED.updated_at)
		RETURNING
			id::text,
			practice_id::text,
			location_id::text,
			office_phone,
			external_phone,
			COALESCE(display_name, ''),
			COALESCE(name_source, ''),
			outbound_blocked,
			created_at,
			updated_at
	`, practiceID, locationID, sender, destination, now).Scan(
		&thread.ID,
		&thread.PracticeID,
		&thread.LocationID,
		&thread.OfficePhone,
		&thread.ExternalPhone,
		&thread.DisplayName,
		&thread.NameSource,
		&thread.OutboundBlocked,
		&thread.CreatedAt,
		&thread.UpdatedAt,
	)
	return thread, err
}

func insertOutboundMessage(
	ctx context.Context,
	tx pgx.Tx,
	input outboundMessageInput,
) (string, error) {
	messageID := uuid.NewString()
	_, err := tx.Exec(ctx, `
		INSERT INTO messaging_messages (
			id,
			thread_id,
			practice_id,
			location_id,
			direction,
			body,
			sender,
			destination,
			delivery_state,
			safe_failure_code,
			task_id,
			retry_of_message_id,
			created_by_kind,
			created_by_subject,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, 'OUTBOUND', NULLIF($5, ''), $6, $7, $8,
			NULLIF($9, ''), NULLIF($10, '')::uuid, NULLIF($11, '')::uuid,
			$12, $13, $14, $14
		)
	`, messageID, input.ThreadID, input.PracticeID, input.LocationID,
		input.Body, input.Sender, input.Destination, input.Delivery,
		input.FailureCode, input.TaskID, input.RetryOfMessageID,
		input.CreatorKind, input.CreatorSubject, input.CreatedAt,
	)
	return messageID, err
}

func (m *Module) skipTaskAcknowledgement(
	ctx context.Context,
	tx pgx.Tx,
	claim work.TaskAcknowledgementClaim,
	code string,
	now time.Time,
) (bool, error) {
	if err := m.work.MarkTaskAcknowledgementNotNeeded(ctx, tx, claim.ID, code, now); err != nil {
		return false, err
	}
	return m.finishTaskAcknowledgement(ctx, tx, claim.PracticeID, "commit skipped Task acknowledgement "+code)
}

func (m *Module) finishTaskAcknowledgement(ctx context.Context, tx pgx.Tx, practiceID, step string) (bool, error) {
	if _, err := m.access.RecordWorkspaceChange(ctx, tx, practiceID); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("%s: %w", step, err)
	}
	return true, nil
}

func lockPatientAcknowledgements(ctx context.Context, tx pgx.Tx, practiceID, phone string, now time.Time) (bool, error) {
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtextextended('acuity.messaging.acknowledgement:' || $1, 0) # hashtextextended($2, 1))
	`, practiceID, phone); err != nil {
		return false, fmt.Errorf("lock patient acknowledgements: %w", err)
	}
	var sent bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM messaging_threads thread
			JOIN messaging_messages message ON message.thread_id = thread.id
			WHERE thread.practice_id = $1
				AND thread.external_phone = $2
				AND message.direction = 'OUTBOUND'
				AND message.created_by_kind = $3
				AND message.created_by_subject = $4
				AND message.delivery_state <> 'FAILED'
				AND message.created_at > $5::timestamptz - interval '24 hours'
		)
	`, practiceID, phone, access.ActorService, automaticTaskAcknowledgementActor, now).Scan(&sent)
	if err != nil {
		return false, fmt.Errorf("find recent patient acknowledgement: %w", err)
	}
	return sent, nil
}

func insertMessageProviderCommand(
	ctx context.Context,
	tx pgx.Tx,
	input messageProviderCommandInput,
) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO messaging_provider_commands (
			id,
			message_id,
			practice_id,
			location_id,
			actor_subject,
			idempotency_key,
			input_fingerprint,
			callback_token,
			messaging_profile_id,
			next_attempt_at,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10, $10)
	`, uuid.NewString(), input.MessageID, input.PracticeID, input.LocationID,
		input.ActorSubject, input.IdempotencyKey, input.InputFingerprint,
		input.CallbackToken, input.MessagingProfileID, input.CreatedAt,
	)
	return err
}

func (m *Module) QueueNextTaskAcknowledgement(ctx context.Context) (bool, error) {
	if m.database == nil || m.access == nil || m.work == nil {
		return false, ErrInvalidInput
	}
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return false, fmt.Errorf("begin automatic Task acknowledgement: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	now := m.now()
	claim, found, err := m.work.ClaimNextTaskAcknowledgement(ctx, tx, now)
	if err != nil {
		return false, err
	}
	if !found {
		if err := tx.Commit(ctx); err != nil {
			return false, fmt.Errorf("commit empty automatic Task acknowledgement claim: %w", err)
		}
		return false, nil
	}
	deadline := claim.CreatedAt.Add(automaticTaskAcknowledgementMaxAge)
	if claim.TaskState != work.TaskOpen || !now.Before(deadline) {
		failureCode := "TASK_ALREADY_RESOLVED"
		if claim.TaskState == work.TaskOpen {
			failureCode = claim.SafeFailureCode
			if failureCode == "" {
				failureCode = "ACKNOWLEDGEMENT_EXPIRED"
			}
		}
		return m.skipTaskAcknowledgement(ctx, tx, claim, failureCode, now)
	}

	nextAttemptAt := now.Add(automaticTaskAcknowledgementConfigurationRetryDelay)
	if nextAttemptAt.After(deadline) {
		nextAttemptAt = deadline
	}
	var sender, profileID string
	var active bool
	if err := tx.QueryRow(ctx, `
		SELECT sender, messaging_profile_id, active
		FROM messaging_location_configurations
		WHERE practice_id = $1 AND location_id = $2
		FOR SHARE
	`, claim.PracticeID, claim.LocationID).Scan(&sender, &profileID, &active); err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return false, fmt.Errorf("load automatic acknowledgement sender: %w", err)
		}
		if err := m.work.DeferTaskAcknowledgement(
			ctx,
			tx,
			claim.ID,
			"SENDER_CONFIGURATION_UNAVAILABLE",
			now,
			nextAttemptAt,
		); err != nil {
			return false, err
		}
		return m.finishTaskAcknowledgement(ctx, tx, claim.PracticeID, "commit unavailable automatic acknowledgement sender")
	}

	if !active {
		if err := m.work.DeferTaskAcknowledgement(
			ctx,
			tx,
			claim.ID,
			"SENDER_CONFIGURATION_INACTIVE",
			now,
			nextAttemptAt,
		); err != nil {
			return false, err
		}
		return m.finishTaskAcknowledgement(ctx, tx, claim.PracticeID, "commit inactive automatic acknowledgement sender")
	}

	recentlyAcknowledged, err := lockPatientAcknowledgements(ctx, tx, claim.PracticeID, claim.Phone, now)
	if err != nil {
		return false, err
	}
	if recentlyAcknowledged {
		return m.skipTaskAcknowledgement(ctx, tx, claim, "RECENTLY_ACKNOWLEDGED", now)
	}
	thread, err := findOrCreateMessageThread(
		ctx,
		tx,
		claim.PracticeID,
		claim.LocationID,
		sender,
		claim.Phone,
		now,
	)
	if err != nil {
		return false, fmt.Errorf("find automatic acknowledgement Message Thread: %w", err)
	}
	lockedTask, err := m.work.LockTaskAcknowledgementTask(ctx, tx, claim)
	if err != nil {
		if errors.Is(err, work.ErrConflict) {
			return false, fmt.Errorf("automatic acknowledgement Task changed during queue: %w", ErrConflict)
		}
		return false, err
	}
	if lockedTask.State != work.TaskOpen {
		return m.skipTaskAcknowledgement(ctx, tx, claim, "TASK_ALREADY_RESOLVED", now)
	}

	delivery := DeliverySending
	failureCode := ""
	if thread.OutboundBlocked {
		delivery = DeliveryFailed
		failureCode = "OUTBOUND_BLOCKED"
	}
	messageID, err := insertOutboundMessage(ctx, tx, outboundMessageInput{
		ThreadID:       thread.ID,
		PracticeID:     claim.PracticeID,
		LocationID:     claim.LocationID,
		Body:           automaticTaskAcknowledgementCopy,
		Sender:         sender,
		Destination:    claim.Phone,
		Delivery:       delivery,
		FailureCode:    failureCode,
		TaskID:         claim.TaskID,
		CreatorKind:    access.ActorService,
		CreatorSubject: automaticTaskAcknowledgementActor,
		CreatedAt:      now,
	})
	if err != nil {
		return false, fmt.Errorf("commit automatic Task acknowledgement Message: %w", err)
	}
	if delivery == DeliverySending {
		callbackToken, err := newOpaqueToken()
		if err != nil {
			return false, err
		}
		idempotency := "automatic-task-acknowledgement:" + claim.TaskID
		fingerprint := sha256.Sum256([]byte(strings.Join([]string{
			claim.PracticeID,
			claim.LocationID,
			claim.TaskID,
			sender,
			claim.Phone,
			automaticTaskAcknowledgementCopy,
		}, "\x00")))
		if err := insertMessageProviderCommand(ctx, tx, messageProviderCommandInput{
			MessageID:          messageID,
			PracticeID:         claim.PracticeID,
			LocationID:         claim.LocationID,
			ActorSubject:       automaticTaskAcknowledgementActor,
			IdempotencyKey:     idempotency,
			InputFingerprint:   fingerprint[:],
			CallbackToken:      callbackToken,
			MessagingProfileID: profileID,
			CreatedAt:          now,
		}); err != nil {
			return false, fmt.Errorf("commit automatic acknowledgement provider command: %w", err)
		}
	}
	if err := m.work.MarkTaskAcknowledgementQueued(
		ctx,
		tx,
		claim.ID,
		messageID,
		now,
	); err != nil {
		return false, err
	}
	return m.finishTaskAcknowledgement(ctx, tx, claim.PracticeID, "commit automatic Task acknowledgement")
}

func (m *Module) SendAgain(
	ctx context.Context,
	command SendAgainCommand,
) (Message, MessageCreateStatus, error) {
	command.Identity.Subject = strings.TrimSpace(command.Identity.Subject)
	command.MessageID = strings.TrimSpace(command.MessageID)
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	if command.Identity.Subject == "" ||
		command.MessageID == "" ||
		!idempotencyKey.MatchString(command.IdempotencyKey) {
		return Message{}, "", ErrInvalidInput
	}
	original, err := m.readMessageForRetry(ctx, command)
	if err != nil {
		return Message{}, "", err
	}
	replayed, found, err := m.loadSendAgainReplay(ctx, command, original)
	if err != nil {
		return Message{}, "", err
	}
	if found {
		replayed, err = m.withSender(ctx, replayed)
		if err != nil {
			return Message{}, "", err
		}
		return replayed, MessageDuplicate, nil
	}
	if original.Delivery != DeliveryFailed &&
		(original.Delivery != DeliveryUnknown ||
			!command.DuplicateRiskAcknowledged) {
		return Message{}, "", ErrConflict
	}
	attachmentID := ""
	if len(original.Attachments) > 0 {
		content, err := m.OpenAttachment(
			ctx,
			command.Identity,
			original.Attachments[0].ID,
		)
		if err != nil {
			return Message{}, "", err
		}
		retryAttachmentID := uuid.NewSHA1(
			uuid.NameSpaceOID,
			[]byte(strings.Join([]string{
				original.Thread.PracticeID,
				command.Identity.Subject,
				command.IdempotencyKey,
				original.ID,
			}, "\x00")),
		).String()
		clone, err := m.uploadAttachment(ctx, UploadAttachmentCommand{
			Identity:     command.Identity,
			PracticeID:   original.Thread.PracticeID,
			LocationID:   original.Thread.LocationID,
			FileName:     content.Attachment.FileName,
			DeclaredType: content.Attachment.ContentType,
			Content:      content.Content,
		}, retryAttachmentID, command.IdempotencyKey, original.ID)
		if err != nil {
			return Message{}, "", err
		}
		attachmentID = clone.ID
	}
	return m.Send(ctx, SendCommand{
		Identity:                  command.Identity,
		PracticeID:                original.Thread.PracticeID,
		LocationID:                original.Thread.LocationID,
		ThreadID:                  original.Thread.ID,
		Destination:               original.Destination,
		Body:                      original.Body,
		TaskID:                    original.TaskID,
		AttachmentID:              attachmentID,
		RetryOfMessageID:          original.ID,
		DuplicateRiskAcknowledged: command.DuplicateRiskAcknowledged,
		IdempotencyKey:            command.IdempotencyKey,
	})
}

func (m *Module) readMessageForRetry(
	ctx context.Context,
	command SendAgainCommand,
) (Message, error) {
	var practiceID, locationID string
	if err := m.database.QueryRow(ctx, `
		SELECT practice_id::text, location_id::text
		FROM messaging_messages
		WHERE id = $1
	`, command.MessageID).Scan(&practiceID, &locationID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Message{}, ErrDenied
		}
		return Message{}, fmt.Errorf("resolve Message retry scope: %w", err)
	}
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Message{}, fmt.Errorf("begin Message retry read: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(
			hashtextextended($1, 0)
				# hashtextextended($2, 1)
				# hashtextextended($3, 2)
		)
	`, practiceID, command.Identity.Subject,
		command.IdempotencyKey,
	); err != nil {
		return Message{}, fmt.Errorf("lock Message retry read: %w", err)
	}
	if _, err := m.access.LockReadAuthorization(
		ctx,
		tx,
		command.Identity,
		practiceID,
		locationID,
	); err != nil {
		return Message{}, messagingAccessError(err)
	}
	message, err := loadMessage(ctx, tx, command.MessageID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, ErrDenied
	}
	if err != nil {
		return Message{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Message{}, fmt.Errorf("commit Message retry read: %w", err)
	}
	return message, nil
}

func (m *Module) loadSendAgainReplay(
	ctx context.Context,
	command SendAgainCommand,
	original Message,
) (Message, bool, error) {
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Message{}, false, fmt.Errorf("begin Message new-attempt replay: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	replayed, err := loadNewAttempt(ctx, tx, original.Thread.ID, original.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, false, nil
	}
	if err != nil {
		return Message{}, false, err
	}
	if _, err := m.access.LockMutationAuthorization(
		ctx,
		tx,
		command.Identity,
		replayed.Thread.PracticeID,
		replayed.Thread.LocationID,
	); err != nil {
		return Message{}, false, messagingAccessError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Message{}, false, fmt.Errorf("commit Message new-attempt replay: %w", err)
	}
	return replayed, true, nil
}

func (m *Module) ProcessNextCommand(ctx context.Context) (bool, error) {
	if m.database == nil || m.access == nil || m.provider == nil {
		return false, ErrInvalidInput
	}
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return false, fmt.Errorf("begin Message provider command: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var command ProviderCommand
	var practiceID string
	var commandCreatedAt time.Time
	var attachmentID string
	var acknowledgementCreatedAt *time.Time
	var blocked, active bool
	if err := tx.QueryRow(ctx, `
		SELECT
			provider_command.id::text,
			message.id::text,
			message.practice_id::text,
			provider_command.created_at,
			message.sender,
			message.destination,
			COALESCE(message.body, ''),
			provider_command.callback_token,
			provider_command.messaging_profile_id,
			COALESCE(attachment.id::text, ''),
			thread.outbound_blocked,
			COALESCE(configuration.active, false),
			acknowledgement.created_at
		FROM messaging_provider_commands provider_command
		JOIN messaging_messages message
			ON message.id = provider_command.message_id
		JOIN messaging_threads thread
			ON thread.id = message.thread_id
		LEFT JOIN messaging_location_configurations configuration
			ON configuration.practice_id = message.practice_id
			AND configuration.location_id = message.location_id
			AND configuration.sender = message.sender
			AND configuration.messaging_profile_id =
				provider_command.messaging_profile_id
		LEFT JOIN messaging_attachments attachment
			ON attachment.message_id = message.id
			AND attachment.state = 'STORED'
		LEFT JOIN work_task_acknowledgements acknowledgement
			ON acknowledgement.message_id = message.id
		WHERE provider_command.state = 'PENDING'
			AND provider_command.next_attempt_at <= $1
		ORDER BY provider_command.created_at, provider_command.id
		FOR UPDATE OF provider_command SKIP LOCKED
		LIMIT 1
	`, m.now()).Scan(
		&command.ID,
		&command.MessageID,
		&practiceID,
		&commandCreatedAt,
		&command.Sender,
		&command.Destination,
		&command.Body,
		&command.CallbackToken,
		&command.MessagingProfileID,
		&attachmentID,
		&blocked,
		&active,
		&acknowledgementCreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			if err := tx.Commit(ctx); err != nil {
				return false, fmt.Errorf("commit empty Message command claim: %w", err)
			}
			return false, nil
		}
		return false, fmt.Errorf("claim Message provider command: %w", err)
	}
	mediaUnavailable := false
	if attachmentID != "" {
		command.MediaURL, err = m.ProviderMediaURL(attachmentID)
		mediaUnavailable = err != nil
	}
	acknowledgementExpired := acknowledgementCreatedAt != nil &&
		!m.now().Before(acknowledgementCreatedAt.Add(automaticTaskAcknowledgementMaxAge))
	if blocked || !active || mediaUnavailable || acknowledgementExpired {
		code := "OUTBOUND_BLOCKED"
		if !active {
			code = "SENDER_CONFIGURATION_CHANGED"
		}
		if mediaUnavailable {
			code = "ATTACHMENT_UNAVAILABLE"
		}
		if acknowledgementExpired {
			code = "ACKNOWLEDGEMENT_EXPIRED"
		}
		if _, err := tx.Exec(ctx, `
			UPDATE messaging_provider_commands
			SET state = 'FAILED', last_error_code = $2, completed_at = $3,
				updated_at = $3
			WHERE id = $1
		`, command.ID, code, m.now()); err != nil {
			return false, fmt.Errorf("fail pre-write Message command: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE messaging_messages
			SET delivery_state = 'FAILED', safe_failure_code = $2,
				version = version + 1, updated_at = $3
			WHERE id = $1
		`, command.MessageID, code, m.now()); err != nil {
			return false, fmt.Errorf("fail pre-write Message: %w", err)
		}
		if _, err := m.access.RecordWorkspaceChange(ctx, tx, practiceID); err != nil {
			return false, err
		}
		if err := tx.Commit(ctx); err != nil {
			return false, fmt.Errorf("commit pre-write Message failure: %w", err)
		}
		return true, nil
	}
	writeStartedAt := m.now()
	if _, err := tx.Exec(ctx, `
		UPDATE messaging_provider_commands
		SET state = 'WRITING', write_started_at = $2, updated_at = $2
		WHERE id = $1
	`, command.ID, writeStartedAt); err != nil {
		return false, fmt.Errorf("mark Message provider write begun: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit Message provider write intent: %w", err)
	}

	result, providerErr := m.provider.Send(ctx, command)
	resultCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		providerResultWriteTimeout,
	)
	defer cancel()
	commandState := "SENT"
	deliveryState := DeliverySent
	errorCode := ""
	providerMessageID := strings.TrimSpace(result.MessageID)
	finishedAt := m.now()
	if providerErr != nil || providerMessageID == "" {
		commandState = "UNKNOWN"
		deliveryState = DeliveryUnknown
		errorCode = "PROVIDER_OUTCOME_UNKNOWN"
		switch {
		case errors.Is(providerErr, ErrRejected):
			commandState = "FAILED"
			deliveryState = DeliveryFailed
			errorCode = "PROVIDER_REJECTED"
		case errors.Is(providerErr, ErrTemporary):
			providerMessageID = ""
			errorCode = "PROVIDER_TEMPORARILY_UNAVAILABLE"
			if finishedAt.Before(commandCreatedAt.Add(providerTemporaryRetryWindow)) {
				return true, m.deferTemporaryCommand(resultCtx, command.ID, finishedAt)
			}
			commandState = "FAILED"
			deliveryState = DeliveryFailed
		}
	}
	finishTx, err := m.database.BeginTx(resultCtx, pgx.TxOptions{})
	if err != nil {
		return true, fmt.Errorf("begin Message provider result: %w", err)
	}
	defer func() { _ = finishTx.Rollback(resultCtx) }()
	if _, err := finishTx.Exec(resultCtx, `
		UPDATE messaging_provider_commands
		SET
			state = $2,
			provider_message_id = NULLIF($3, ''),
			last_error_code = NULLIF($4, ''),
			completed_at = $5,
			reconcile_until = CASE
				WHEN $2 = 'UNKNOWN'
					THEN $5::timestamptz + interval '24 hours'
				ELSE NULL
			END,
			updated_at = $5
		WHERE id = $1 AND state = 'WRITING'
	`, command.ID, commandState, providerMessageID, errorCode, finishedAt); err != nil {
		return true, fmt.Errorf("record Message provider command result: %w", err)
	}
	if _, err := finishTx.Exec(resultCtx, `
		UPDATE messaging_messages
		SET
			delivery_state = $2,
			provider_message_id = NULLIF($3, ''),
			safe_failure_code = NULLIF($4, ''),
			version = version + 1,
			updated_at = $5
		WHERE id = $1 AND delivery_state = 'SENDING'
	`, command.MessageID, deliveryState, providerMessageID, errorCode, finishedAt); err != nil {
		return true, fmt.Errorf("project Message provider result: %w", err)
	}
	if m.work != nil {
		if err := m.work.ApplyTextReply(resultCtx, finishTx, command.MessageID); err != nil {
			return true, err
		}
	}
	if _, err := m.access.RecordWorkspaceChange(
		resultCtx,
		finishTx,
		practiceID,
	); err != nil {
		return true, err
	}
	if err := finishTx.Commit(resultCtx); err != nil {
		return true, fmt.Errorf("commit Message provider result: %w", err)
	}
	return true, nil
}

func (m *Module) deferTemporaryCommand(
	ctx context.Context,
	commandID string,
	now time.Time,
) error {
	if _, err := m.database.Exec(ctx, `
		UPDATE messaging_provider_commands
		SET
			state = 'PENDING',
			last_error_code = 'PROVIDER_TEMPORARILY_UNAVAILABLE',
			write_started_at = NULL,
			next_attempt_at = $3,
			updated_at = $2
		WHERE id = $1 AND state = 'WRITING'
	`, commandID, now, now.Add(providerTemporaryRetryDelay)); err != nil {
		return fmt.Errorf("defer temporarily unavailable Message command: %w", err)
	}
	return nil
}

func (m *Module) RecoverInterruptedCommands(ctx context.Context) error {
	if m.database == nil || m.access == nil {
		return ErrInvalidInput
	}
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin Message command recovery: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	rows, err := tx.Query(ctx, `
		UPDATE messaging_provider_commands command
		SET
			state = 'UNKNOWN',
			last_error_code = 'PROVIDER_OUTCOME_UNKNOWN',
			completed_at = $1,
			reconcile_until = $1 + interval '24 hours',
			updated_at = $1
		FROM messaging_messages message
		WHERE command.message_id = message.id
			AND command.state = 'WRITING'
			AND command.write_started_at <
				$1::timestamptz - interval '30 seconds'
		RETURNING message.id::text, message.practice_id::text
	`, m.now())
	if err != nil {
		return fmt.Errorf("recover interrupted Message commands: %w", err)
	}
	defer rows.Close()
	type recovered struct {
		messageID  string
		practiceID string
	}
	recoveredCommands := []recovered{}
	for rows.Next() {
		var item recovered
		if err := rows.Scan(&item.messageID, &item.practiceID); err != nil {
			return fmt.Errorf("scan recovered Message command: %w", err)
		}
		recoveredCommands = append(recoveredCommands, item)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate recovered Message commands: %w", err)
	}
	for _, item := range recoveredCommands {
		if _, err := tx.Exec(ctx, `
			UPDATE messaging_messages
			SET
				delivery_state = 'UNKNOWN',
				safe_failure_code = 'PROVIDER_OUTCOME_UNKNOWN',
				version = version + 1,
				updated_at = $2
			WHERE id = $1 AND delivery_state = 'SENDING'
		`, item.messageID, m.now()); err != nil {
			return fmt.Errorf("project interrupted Message command: %w", err)
		}
		if _, err := m.access.RecordWorkspaceChange(
			ctx,
			tx,
			item.practiceID,
		); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit Message command recovery: %w", err)
	}
	return nil
}

func (m *Module) ReconcileNextCommand(ctx context.Context) (bool, error) {
	if m.database == nil || m.access == nil || m.provider == nil {
		return false, ErrInvalidInput
	}
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return false, fmt.Errorf("begin Message reconciliation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var commandID, messageID, practiceID, providerMessageID string
	if err := tx.QueryRow(ctx, `
		SELECT
			command.id::text,
			message.id::text,
			message.practice_id::text,
			command.provider_message_id
		FROM messaging_provider_commands command
		JOIN messaging_messages message ON message.id = command.message_id
		WHERE command.state IN ('UNKNOWN', 'RECONCILING')
			AND command.provider_message_id IS NOT NULL
			AND command.next_attempt_at <= $1
			AND command.reconcile_until > $1
		ORDER BY command.next_attempt_at, command.created_at, command.id
		FOR UPDATE OF command SKIP LOCKED
		LIMIT 1
	`, m.now()).Scan(
		&commandID,
		&messageID,
		&practiceID,
		&providerMessageID,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			if err := tx.Commit(ctx); err != nil {
				return false, fmt.Errorf("commit empty Message reconciliation: %w", err)
			}
			return false, nil
		}
		return false, fmt.Errorf("claim Message reconciliation: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE messaging_provider_commands
		SET state = 'RECONCILING', updated_at = $2
		WHERE id = $1
	`, commandID, m.now()); err != nil {
		return false, fmt.Errorf("mark Message reconciliation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit Message reconciliation claim: %w", err)
	}

	result, providerErr := m.provider.Reconcile(ctx, providerMessageID)
	finishTx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return true, fmt.Errorf("begin Message reconciliation result: %w", err)
	}
	defer func() { _ = finishTx.Rollback(ctx) }()
	if providerErr != nil ||
		result.MessageID != providerMessageID ||
		(result.State != DeliverySent &&
			result.State != DeliveryDelivered &&
			result.State != DeliveryFailed) {
		if _, err := finishTx.Exec(ctx, `
			UPDATE messaging_provider_commands
			SET
				state = 'UNKNOWN',
				next_attempt_at = LEAST(
					reconcile_until,
					$2::timestamptz + interval '5 minutes'
				),
				last_error_code = 'RECONCILIATION_INCONCLUSIVE',
				updated_at = $2
			WHERE id = $1 AND state = 'RECONCILING'
		`, commandID, m.now()); err != nil {
			return true, fmt.Errorf("retain unknown Message reconciliation: %w", err)
		}
		if err := finishTx.Commit(ctx); err != nil {
			return true, fmt.Errorf("commit unknown Message reconciliation: %w", err)
		}
		return true, nil
	}
	var current DeliveryState
	if err := finishTx.QueryRow(ctx, `
		SELECT delivery_state
		FROM messaging_messages
		WHERE id = $1
		FOR UPDATE
	`, messageID).Scan(&current); err != nil {
		return true, fmt.Errorf("lock reconciled Message: %w", err)
	}
	next, changed, contradictory := advanceDelivery(current, result.State)
	commandState := "SENT"
	if next == DeliveryFailed {
		commandState = "FAILED"
	}
	if contradictory {
		commandState = "UNKNOWN"
	}
	if changed {
		if _, err := finishTx.Exec(ctx, `
			UPDATE messaging_messages
			SET
				delivery_state = $2,
				safe_failure_code = CASE
					WHEN $2 = 'FAILED' THEN 'PROVIDER_DELIVERY_FAILED'
					ELSE NULL
				END,
				version = version + 1,
				updated_at = $3
			WHERE id = $1
		`, messageID, next, m.now()); err != nil {
			return true, fmt.Errorf("project reconciled Message: %w", err)
		}
		if _, err := m.access.RecordWorkspaceChange(
			ctx,
			finishTx,
			practiceID,
		); err != nil {
			return true, err
		}
	}
	if _, err := finishTx.Exec(ctx, `
		UPDATE messaging_provider_commands
		SET
			state = $2,
			next_attempt_at = CASE
				WHEN $2 = 'UNKNOWN' THEN LEAST(
					COALESCE(
						reconcile_until,
						$3::timestamptz + interval '24 hours'
					),
					$3::timestamptz + interval '5 minutes'
				)
				ELSE next_attempt_at
			END,
			last_error_code = CASE
				WHEN $2 = 'UNKNOWN' THEN 'CONTRADICTORY_TERMINAL_EVIDENCE'
				ELSE NULL
			END,
			completed_at = CASE WHEN $2 = 'UNKNOWN' THEN NULL ELSE $3 END,
			updated_at = $3
		WHERE id = $1 AND state = 'RECONCILING'
	`, commandID, commandState, m.now()); err != nil {
		return true, fmt.Errorf("finish Message reconciliation: %w", err)
	}
	if m.work != nil {
		if err := m.work.ApplyTextReply(ctx, finishTx, messageID); err != nil {
			return true, err
		}
	}
	if err := finishTx.Commit(ctx); err != nil {
		return true, fmt.Errorf("commit Message reconciliation result: %w", err)
	}
	return true, nil
}

func (m *Module) ReceiveWebhook(
	ctx context.Context,
	callbackToken string,
	rawBody []byte,
	signatureTimestamp string,
	signature string,
) (WebhookReceipt, error) {
	if m.database == nil ||
		len(rawBody) == 0 ||
		len(rawBody) > 2*1024*1024 {
		return WebhookReceipt{}, ErrInvalidInput
	}
	envelope, validWebhook := unwrapTelnyxWebhook(
		rawBody,
		signatureTimestamp,
		signature,
		m.config.WebhookPublicKeys,
	)
	if !validWebhook {
		return WebhookReceipt{}, ErrInvalidInput
	}
	timestamp, _ := strconv.ParseInt(strings.TrimSpace(signatureTimestamp), 10, 64)
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return WebhookReceipt{}, fmt.Errorf("begin provider receipt: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `
		INSERT INTO messaging_provider_receipts (
			event_id,
			event_type,
			callback_token,
			occurred_at,
			received_at,
			signature_timestamp,
			raw_body
		)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5, $6, $7)
		ON CONFLICT (event_id) DO NOTHING
	`, envelope.Data.ID, envelope.Data.EventType, strings.TrimSpace(callbackToken),
		envelope.Data.OccurredAt, m.now(), timestamp, rawBody,
	)
	if err != nil {
		return WebhookReceipt{}, fmt.Errorf("commit provider receipt: %w", err)
	}
	duplicate := tag.RowsAffected() == 0
	if duplicate {
		var existingCallbackToken string
		var existingRawBody []byte
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(callback_token, ''), raw_body
			FROM messaging_provider_receipts
			WHERE event_id = $1
			FOR UPDATE
		`, envelope.Data.ID).Scan(
			&existingCallbackToken,
			&existingRawBody,
		); err != nil {
			return WebhookReceipt{}, fmt.Errorf(
				"load duplicate provider receipt: %w",
				err,
			)
		}
		if existingCallbackToken != strings.TrimSpace(callbackToken) ||
			!sameWebhookEventData(existingRawBody, rawBody) {
			return WebhookReceipt{}, ErrConflict
		}
		if _, err := tx.Exec(ctx, `
			UPDATE messaging_provider_receipts
			SET duplicate_count = duplicate_count + 1
			WHERE event_id = $1
		`, envelope.Data.ID); err != nil {
			return WebhookReceipt{}, fmt.Errorf("count duplicate provider receipt: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return WebhookReceipt{}, fmt.Errorf("commit provider receipt transaction: %w", err)
	}
	return WebhookReceipt{
		EventID:   envelope.Data.ID,
		Duplicate: duplicate,
	}, nil
}

func unwrapTelnyxWebhook(
	rawBody []byte,
	signatureTimestamp string,
	signature string,
	publicKeys [][]byte,
) (normalizedWebhookEvent, bool) {
	event, err := telnyxapi.VerifyWebhook(rawBody, signatureTimestamp, signature, publicKeys)
	if err != nil {
		return normalizedWebhookEvent{}, false
	}
	envelope, decodeErr := normalizeSDKWebhook(event)
	return envelope, decodeErr == nil
}

func sameWebhookEventData(left []byte, right []byte) bool {
	leftEnvelope, leftErr := decodeNormalizedWebhook(left)
	rightEnvelope, rightErr := decodeNormalizedWebhook(right)
	if leftErr != nil || rightErr != nil ||
		leftEnvelope.Data.RecordType != rightEnvelope.Data.RecordType ||
		leftEnvelope.Data.EventType != rightEnvelope.Data.EventType ||
		leftEnvelope.Data.ID != rightEnvelope.Data.ID ||
		!leftEnvelope.Data.OccurredAt.Equal(rightEnvelope.Data.OccurredAt) {
		return false
	}
	var leftPayload, rightPayload any
	if json.Unmarshal(leftEnvelope.Data.payloadRaw, &leftPayload) != nil ||
		json.Unmarshal(rightEnvelope.Data.payloadRaw, &rightPayload) != nil {
		return false
	}
	leftCanonical, leftErr := json.Marshal(leftPayload)
	rightCanonical, rightErr := json.Marshal(rightPayload)
	return leftErr == nil &&
		rightErr == nil &&
		bytes.Equal(leftCanonical, rightCanonical)
}

func (m *Module) ProcessNextReceipt(ctx context.Context) (bool, error) {
	if m.database == nil || m.access == nil {
		return false, ErrInvalidInput
	}
	claimTx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return false, fmt.Errorf("begin provider receipt claim: %w", err)
	}
	defer func() { _ = claimTx.Rollback(ctx) }()
	var eventID, callbackToken string
	var rawBody []byte
	var receivedAt time.Time
	if err := claimTx.QueryRow(ctx, `
		SELECT event_id, COALESCE(callback_token, ''), raw_body, received_at
		FROM messaging_provider_receipts
		WHERE state = 'PENDING'
			OR (
				state = 'PROCESSING'
				AND processing_started_at <= $1::timestamptz - interval '30 seconds'
			)
		ORDER BY received_at, event_id
		FOR UPDATE SKIP LOCKED
		LIMIT 1
	`, m.now()).Scan(&eventID, &callbackToken, &rawBody, &receivedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			if err := claimTx.Commit(ctx); err != nil {
				return false, fmt.Errorf("commit empty provider receipt claim: %w", err)
			}
			return false, nil
		}
		return false, fmt.Errorf("claim provider receipt: %w", err)
	}
	if _, err := claimTx.Exec(ctx, `
		UPDATE messaging_provider_receipts
		SET state = 'PROCESSING', processing_started_at = $2
		WHERE event_id = $1
	`, eventID, m.now()); err != nil {
		return false, fmt.Errorf("mark provider receipt processing: %w", err)
	}
	if err := claimTx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit provider receipt claim: %w", err)
	}

	envelope, err := decodeNormalizedWebhook(rawBody)
	if err != nil {
		if recordErr := m.finishReceipt(
			ctx,
			eventID,
			"FAILED",
			"INVALID_PROVIDER_EVENT",
		); recordErr != nil {
			return true, recordErr
		}
		return true, nil
	}
	if callbackToken == "" {
		if envelope.Data.EventType == "message.received" {
			err := m.projectInboundReceipt(ctx, eventID, receivedAt, envelope)
			if err == nil {
				return true, nil
			}
			if reason, dropped := inboundTextDropReason(err); dropped {
				observability.Record(m.config.Observer, observability.InboundTextDropped(reason))
				slog.Error("inbound_text_dropped", "event_id", eventID, "reason", reason)
			}
			return true, m.finishProjectionError(ctx, eventID, err)
		}
		return true, m.finishProjectionError(
			ctx,
			eventID,
			errUnmatchedProviderEvent,
		)
	}
	if err := m.projectOutboundReceipt(
		ctx,
		eventID,
		callbackToken,
		envelope,
	); err != nil {
		return true, m.finishProjectionError(ctx, eventID, err)
	}
	return true, nil
}

func inboundTextDropReason(err error) (observability.InboundTextDropReason, bool) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		return observability.InboundTextInvalid, true
	case errors.Is(err, errUnmatchedProviderEvent):
		return observability.InboundTextUnmatched, true
	default:
		return "", false
	}
}

func (m *Module) finishProjectionError(
	ctx context.Context,
	eventID string,
	projectionErr error,
) error {
	switch {
	case errors.Is(projectionErr, ErrInvalidInput):
		return m.finishReceipt(
			ctx,
			eventID,
			"FAILED",
			"INVALID_PROVIDER_EVENT",
		)
	case errors.Is(projectionErr, ErrConflict),
		errors.Is(projectionErr, errUnmatchedProviderEvent):
		return m.finishReceipt(
			ctx,
			eventID,
			"UNKNOWN",
			"UNMATCHED_PROVIDER_EVENT",
		)
	default:
		return projectionErr
	}
}

func (m *Module) CreateFollowUpTask(
	ctx context.Context,
	command CreateFollowUpTaskCommand,
) (work.Task, work.TaskCreateStatus, error) {
	command.MessageID = strings.TrimSpace(command.MessageID)
	command.Title = strings.TrimSpace(command.Title)
	if m.database == nil ||
		m.access == nil ||
		m.work == nil ||
		command.MessageID == "" ||
		len(command.Title) > 500 {
		return work.Task{}, "", ErrInvalidInput
	}
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return work.Task{}, "", fmt.Errorf("begin Message Task creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var threadID, practiceID, locationID, phone string
	if err := tx.QueryRow(ctx, `
		SELECT
			thread.id::text,
			message.practice_id::text,
			message.location_id::text,
			thread.external_phone
		FROM messaging_messages message
		JOIN messaging_threads thread ON thread.id = message.thread_id
		WHERE message.id = $1
		FOR SHARE OF message, thread
	`, command.MessageID).Scan(
		&threadID,
		&practiceID,
		&locationID,
		&phone,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return work.Task{}, "", ErrDenied
		}
		return work.Task{}, "", fmt.Errorf("load source Message: %w", err)
	}
	authorization, err := m.access.LockMutationAuthorization(
		ctx,
		tx,
		command.Identity,
		practiceID,
		locationID,
	)
	if err != nil {
		return work.Task{}, "", messagingAccessError(err)
	}
	task, status, err := m.work.EnsureMessageFollowUp(
		ctx,
		tx,
		work.EnsureMessageFollowUpCommand{
			MessageID:  command.MessageID,
			ThreadID:   threadID,
			PracticeID: practiceID,
			LocationID: locationID,
			Phone:      phone,
			Title:      command.Title,
			Creator:    authorization.Actor,
		},
	)
	if err != nil {
		if errors.Is(err, work.ErrConflict) {
			return work.Task{}, "", ErrConflict
		}
		if errors.Is(err, work.ErrInvalidInput) {
			return work.Task{}, "", ErrInvalidInput
		}
		return work.Task{}, "", err
	}
	result, err := tx.Exec(ctx, `
		UPDATE messaging_messages
		SET
			task_id = $2,
			updated_at = $3,
			version = version + 1
		WHERE id = $1
			AND (task_id IS NULL OR task_id = $2)
	`, command.MessageID, task.ID, m.now().UTC())
	if err != nil {
		return work.Task{}, "", fmt.Errorf("link Message follow-up Task: %w", err)
	}
	if result.RowsAffected() != 1 {
		return work.Task{}, "", ErrConflict
	}
	if status == work.TaskCreated {
		if err := m.access.AuditOperatorMutation(
			ctx,
			tx,
			authorization,
			access.OperatorMutationAudit{
				Action:          "task.created_from_message",
				ResourceType:    "task",
				ResourceID:      task.ID,
				ResourceVersion: task.Version,
				OccurredAt:      task.CreatedAt,
			},
		); err != nil {
			return work.Task{}, "", err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return work.Task{}, "", fmt.Errorf("commit Message Task creation: %w", err)
	}
	return task, status, nil
}

type normalizedWebhookEvent struct {
	Data struct {
		RecordType string
		EventType  string
		ID         string
		OccurredAt time.Time
		Payload    normalizedMessagePayload
		payloadRaw json.RawMessage
	}
}

type normalizedMessagePayload struct {
	ID             string
	From           string
	To             []normalizedRecipient
	DeliveryStatus string
	Text           string
	Media          []normalizedMedia
}

type normalizedRecipient struct {
	Phone  string
	Status string
}

type normalizedMedia struct {
	URL         string
	ContentType string
}

func decodeNormalizedWebhook(rawBody []byte) (normalizedWebhookEvent, error) {
	var event telnyx.UnwrapWebhookEventUnion
	if err := event.UnmarshalJSON(rawBody); err != nil {
		return normalizedWebhookEvent{}, err
	}
	return normalizeSDKWebhook(&event)
}

func normalizeSDKWebhook(event *telnyx.UnwrapWebhookEventUnion) (normalizedWebhookEvent, error) {
	if event == nil {
		return normalizedWebhookEvent{}, ErrInvalidInput
	}
	if event.Data.RecordType != "event" ||
		strings.TrimSpace(event.Data.EventType) == "" ||
		strings.TrimSpace(event.Data.ID) == "" ||
		event.Data.OccurredAt.IsZero() {
		return normalizedWebhookEvent{}, ErrInvalidInput
	}
	var envelope normalizedWebhookEvent
	envelope.Data.RecordType = event.Data.RecordType
	envelope.Data.EventType = event.Data.EventType
	envelope.Data.ID = event.Data.ID
	envelope.Data.OccurredAt = event.Data.OccurredAt
	switch event.Data.EventType {
	case "message.sent", "message.finalized":
		payload := event.AsDeliveryUpdateWebhookEvent().Data.Payload
		envelope.Data.Payload = normalizeOutboundPayload(payload)
		envelope.Data.payloadRaw = json.RawMessage(payload.RawJSON())
	case "message.received":
		payload := event.AsInboundMessageWebhookEvent().Data.Payload
		envelope.Data.Payload = normalizeInboundPayload(payload)
		envelope.Data.payloadRaw = json.RawMessage(payload.RawJSON())
	default:
		var rawEnvelope struct {
			Data struct {
				Payload json.RawMessage `json:"payload"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(event.RawJSON()), &rawEnvelope); err != nil {
			return normalizedWebhookEvent{}, err
		}
		envelope.Data.payloadRaw = rawEnvelope.Data.Payload
	}
	if len(envelope.Data.payloadRaw) == 0 {
		return normalizedWebhookEvent{}, ErrInvalidInput
	}
	return envelope, nil
}

func normalizeOutboundPayload(payload telnyx.OutboundMessagePayload) normalizedMessagePayload {
	result := normalizedMessagePayload{
		ID:   payload.ID,
		From: payload.From.PhoneNumber,
		Text: payload.Text,
	}
	result.To = make([]normalizedRecipient, 0, len(payload.To))
	for _, recipient := range payload.To {
		result.To = append(result.To, normalizedRecipient{
			Phone:  recipient.PhoneNumber,
			Status: recipient.Status,
		})
	}
	if len(result.To) > 0 {
		result.DeliveryStatus = result.To[0].Status
	}
	result.Media = make([]normalizedMedia, 0, len(payload.Media))
	for _, media := range payload.Media {
		result.Media = append(result.Media, normalizedMedia{
			URL:         media.URL,
			ContentType: media.ContentType,
		})
	}
	return result
}

func normalizeInboundPayload(payload telnyx.MessagingInboundMessagePayload) normalizedMessagePayload {
	result := normalizedMessagePayload{
		ID:   payload.ID,
		From: payload.From.PhoneNumber,
		Text: payload.Text,
	}
	recipients := payload.To.OfMessagingInboundMessagePayloadToArray
	result.To = make([]normalizedRecipient, 0, max(len(recipients), 1))
	for _, recipient := range recipients {
		result.To = append(result.To, normalizedRecipient{
			Phone:  recipient.PhoneNumber,
			Status: recipient.Status,
		})
	}
	if len(recipients) == 0 && payload.To.OfString != "" {
		result.To = append(result.To, normalizedRecipient{Phone: payload.To.OfString})
	}
	result.Media = make([]normalizedMedia, 0, len(payload.Media))
	for _, media := range payload.Media {
		result.Media = append(result.Media, normalizedMedia{
			URL:         media.URL,
			ContentType: media.ContentType,
		})
	}
	return result
}

func (m *Module) projectOutboundReceipt(
	ctx context.Context,
	eventID string,
	callbackToken string,
	envelope normalizedWebhookEvent,
) error {
	payload := envelope.Data.Payload
	payload.ID = strings.TrimSpace(payload.ID)
	if payload.ID == "" {
		return ErrInvalidInput
	}
	status := payload.DeliveryStatus
	if status == "" && len(payload.To) > 0 {
		status = payload.To[0].Status
	}
	evidence, ok := deliveryEvidence(
		envelope.Data.EventType,
		status,
	)
	if !ok {
		return ErrInvalidInput
	}
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin delivery projection: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var commandID, messageID, practiceID, providerMessageID string
	var current DeliveryState
	if err := tx.QueryRow(ctx, `
		SELECT
			provider_command.id::text,
			message.id::text,
			message.practice_id::text,
			message.delivery_state,
			COALESCE(message.provider_message_id, '')
		FROM messaging_provider_commands provider_command
		JOIN messaging_messages message
			ON message.id = provider_command.message_id
		WHERE provider_command.callback_token = $1
		FOR UPDATE OF provider_command, message
	`, callbackToken).Scan(
		&commandID,
		&messageID,
		&practiceID,
		&current,
		&providerMessageID,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errUnmatchedProviderEvent
		}
		return err
	}
	if providerMessageID != "" && providerMessageID != payload.ID {
		return ErrConflict
	}
	next, changed, contradictory := advanceDelivery(current, evidence)
	if contradictory {
		if _, err := tx.Exec(ctx, `
			UPDATE messaging_provider_commands
			SET state = 'RECONCILING',
				last_error_code = 'CONTRADICTORY_TERMINAL_EVIDENCE',
				next_attempt_at = LEAST(
					COALESCE(
						reconcile_until,
						$2::timestamptz + interval '24 hours'
					),
					$2::timestamptz + interval '5 minutes'
				),
				reconcile_until = COALESCE(
					reconcile_until,
					$2::timestamptz + interval '24 hours'
				),
				updated_at = $2
			WHERE id = $1
		`, commandID, m.now()); err != nil {
			return fmt.Errorf("retain contradictory delivery evidence: %w", err)
		}
	}
	if changed {
		if _, err := tx.Exec(ctx, `
			UPDATE messaging_messages
			SET
				delivery_state = $2,
				provider_message_id = COALESCE(provider_message_id, $3),
				safe_failure_code = CASE
					WHEN $2 = 'FAILED' THEN 'PROVIDER_DELIVERY_FAILED'
					ELSE NULL
				END,
				version = version + 1,
				updated_at = $4
			WHERE id = $1
		`, messageID, next, payload.ID, m.now()); err != nil {
			return fmt.Errorf("project delivery state: %w", err)
		}
		if _, err := m.access.RecordWorkspaceChange(
			ctx,
			tx,
			practiceID,
		); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE messaging_provider_commands
		SET
			provider_message_id = COALESCE(provider_message_id, $2),
			state = CASE
				WHEN state = 'UNKNOWN' AND $3 IN ('SENT', 'DELIVERED')
					THEN 'SENT'
				WHEN state = 'UNKNOWN' AND $3 = 'FAILED'
					THEN 'FAILED'
				ELSE state
			END,
			updated_at = $4
		WHERE id = $1
	`, commandID, payload.ID, evidence, m.now()); err != nil {
		return fmt.Errorf("correlate provider delivery evidence: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE messaging_provider_receipts
		SET state = 'APPLIED', projected_at = $2,
			projection_error_code = NULL
		WHERE event_id = $1
	`, eventID, m.now()); err != nil {
		return fmt.Errorf("mark delivery receipt applied: %w", err)
	}
	if m.work != nil {
		if err := m.work.ApplyTextReply(ctx, tx, messageID); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delivery projection: %w", err)
	}
	return nil
}

func (m *Module) projectInboundReceipt(
	ctx context.Context,
	eventID string,
	receivedAt time.Time,
	envelope normalizedWebhookEvent,
) error {
	if m.work == nil {
		return fmt.Errorf("project inbound Message: Work module is not configured")
	}
	payload := envelope.Data.Payload
	providerMessageID := strings.TrimSpace(payload.ID)
	body := strings.TrimSpace(payload.Text)
	from, fromErr := normalizePhone(payload.From)
	toValue := ""
	if len(payload.To) > 0 {
		toValue = payload.To[0].Phone
	}
	to, toErr := normalizePhone(toValue)
	if providerMessageID == "" ||
		fromErr != nil ||
		toErr != nil {
		return ErrInvalidInput
	}
	tx, err := m.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin inbound Message projection: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var practiceID, locationID string
	if err := tx.QueryRow(ctx, `
		SELECT practice_id::text, location_id::text
		FROM messaging_location_configurations
		WHERE sender = $1 AND active
		FOR SHARE
	`, to).Scan(&practiceID, &locationID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errUnmatchedProviderEvent
		}
		return err
	}
	occurredAt := envelope.Data.OccurredAt
	var threadID string
	var wasBlocked bool
	var priorOptOutAt *time.Time
	var priorOptOutEventID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO messaging_threads (
			practice_id,
			location_id,
			office_phone,
			external_phone,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $5)
		ON CONFLICT (
			practice_id,
			location_id,
			office_phone,
			external_phone
		)
		DO UPDATE SET updated_at = GREATEST(
			messaging_threads.updated_at,
			EXCLUDED.updated_at
		)
		RETURNING
			id::text,
			outbound_blocked,
			opt_out_evidence_at,
			COALESCE(opt_out_evidence_event_id, '')
	`, practiceID, locationID, to, from, occurredAt).Scan(
		&threadID,
		&wasBlocked,
		&priorOptOutAt,
		&priorOptOutEventID,
	); err != nil {
		return fmt.Errorf("find inbound Message Thread: %w", err)
	}
	messageID := uuid.NewString()
	tag, err := tx.Exec(ctx, `
		INSERT INTO messaging_messages (
			id,
			thread_id,
			practice_id,
			location_id,
			direction,
			body,
			sender,
			destination,
			delivery_state,
			provider_message_id,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, 'INBOUND', NULLIF($5, ''), $6, $7,
			'DELIVERED', $8, $9, $9
		)
		ON CONFLICT (provider_message_id) DO NOTHING
	`, messageID, threadID, practiceID, locationID, body, from, to,
		providerMessageID, occurredAt,
	)
	if err != nil {
		return fmt.Errorf("append inbound Message: %w", err)
	}
	inserted := tag.RowsAffected() > 0
	if inserted {
		for position, media := range payload.Media {
			if err := recordInboundAttachment(
				ctx, tx, practiceID, locationID, messageID, media,
				position, len(payload.Media), occurredAt,
			); err != nil {
				return err
			}
		}
	}
	blocked := isStop(body)
	started := isStart(body)
	review := inserted && !blocked && !started
	if review {
		blockedSender, err := isBlockedSender(ctx, tx, practiceID, from)
		if err != nil {
			return err
		}
		review = !blockedSender
	}
	var answered officeText
	if review {
		answered, err = lastOfficeText(ctx, tx, threadID, occurredAt)
		if err != nil {
			return err
		}
		courtesyAfterOfficeText := answered.found && len(payload.Media) == 0 && isCourtesyReply(body)
		review = !courtesyAfterOfficeText && !answered.stopJustSent
	}
	if review {
		reviewAt := occurredAt
		if now := m.now(); now.Sub(receivedAt) > reviewStartsAtProjectionWhenTextDelayed {
			reviewAt = now
		}
		if err := m.work.EnsureInboundMessageReview(ctx, tx, practiceID, locationID, from, threadID, messageID, answered.staffSubject, reviewAt); err != nil {
			return fmt.Errorf("project inbound Message review: %w", err)
		}
	}
	isNewerOptOutEvidence := priorOptOutAt == nil ||
		occurredAt.After(*priorOptOutAt) ||
		(occurredAt.Equal(*priorOptOutAt) &&
			((blocked && !wasBlocked) ||
				(blocked == wasBlocked &&
					eventID > priorOptOutEventID)))
	applyOptOut := (blocked || started) && isNewerOptOutEvidence
	optOutChanged := applyOptOut &&
		((blocked && !wasBlocked) || (started && wasBlocked))
	if applyOptOut {
		if _, err := tx.Exec(ctx, `
			UPDATE messaging_threads
			SET
				outbound_blocked = $2,
				opt_out_evidence_at = $3,
				opt_out_evidence_event_id = $4,
				updated_at = GREATEST(updated_at, $3)
			WHERE id = $1
		`, threadID, blocked, occurredAt, eventID); err != nil {
			return fmt.Errorf("project provider opt-out evidence: %w", err)
		}
		if blocked {
			if _, err := tx.Exec(ctx, `
				WITH failed_commands AS (
					UPDATE messaging_provider_commands command
					SET
						state = 'FAILED',
						last_error_code = 'OUTBOUND_BLOCKED',
						completed_at = $2,
						updated_at = $2
					FROM messaging_messages message
					WHERE command.message_id = message.id
						AND message.thread_id = $1
						AND command.state = 'PENDING'
					RETURNING message.id
				)
				UPDATE messaging_messages message
				SET
					delivery_state = 'FAILED',
					safe_failure_code = 'OUTBOUND_BLOCKED',
					version = version + 1,
					updated_at = $2
				FROM failed_commands
				WHERE message.id = failed_commands.id
			`, threadID, m.now()); err != nil {
				return fmt.Errorf("fail queued Messages after opt-out: %w", err)
			}
		}
	}
	if inserted || optOutChanged {
		if _, err := m.access.RecordWorkspaceChange(
			ctx,
			tx,
			practiceID,
		); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE messaging_provider_receipts
		SET state = 'APPLIED', projected_at = $2,
			projection_error_code = NULL
		WHERE event_id = $1
	`, eventID, m.now()); err != nil {
		return fmt.Errorf("mark inbound receipt applied: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit inbound Message projection: %w", err)
	}
	return nil
}

func recordInboundAttachment(
	ctx context.Context,
	tx pgx.Tx,
	practiceID string,
	locationID string,
	messageID string,
	media normalizedMedia,
	position int,
	count int,
	occurredAt time.Time,
) error {
	providerMediaURL := strings.TrimSpace(media.URL)
	provisionalType := strings.ToLower(strings.TrimSpace(media.ContentType))
	if _, ok := attachmentExtensions[provisionalType]; !ok {
		if strings.EqualFold(filepath.Ext(providerMediaURL), ".pdf") {
			provisionalType = "application/pdf"
		} else {
			provisionalType = "image/jpeg"
		}
	}
	fileName := AttachmentFileName(provisionalType)
	if count > 1 {
		extension := filepath.Ext(fileName)
		fileName = fmt.Sprintf("%s-%d%s", strings.TrimSuffix(fileName, extension), position+1, extension)
	}
	state := AttachmentProcessing
	parsedMediaURL, parseErr := url.Parse(providerMediaURL)
	if parseErr != nil ||
		parsedMediaURL.Scheme != "https" ||
		parsedMediaURL.Host == "" {
		state = AttachmentUnavailable
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO messaging_attachments (
			id,
			practice_id,
			location_id,
			message_id,
			direction,
			state,
			file_name,
			content_type,
			provider_media_url,
			position,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, 'INBOUND', $5, $6, $7, $8, $9, $10, $10
		)
	`, uuid.NewString(), practiceID, locationID, messageID, state,
		fileName, provisionalType, providerMediaURL, position, occurredAt,
	); err != nil {
		return fmt.Errorf("record inbound attachment: %w", err)
	}
	return nil
}

func (m *Module) finishReceipt(
	ctx context.Context,
	eventID string,
	state string,
	errorCode string,
) error {
	if _, err := m.database.Exec(ctx, `
		UPDATE messaging_provider_receipts
		SET state = $2, projection_error_code = $3, projected_at = $4
		WHERE event_id = $1
	`, eventID, state, errorCode, m.now()); err != nil {
		return fmt.Errorf("finish provider receipt: %w", err)
	}
	return nil
}

func deliveryEvidence(
	eventType string,
	status string,
) (DeliveryState, bool) {
	if state, known := providerDeliveryState(status); known {
		return state, true
	}
	if eventType == "message.sent" {
		return DeliverySent, true
	}
	return "", false
}

func advanceDelivery(
	current DeliveryState,
	evidence DeliveryState,
) (DeliveryState, bool, bool) {
	if current == evidence {
		return current, false, false
	}
	switch current {
	case DeliverySending, DeliveryUnknown:
		return evidence, true, false
	case DeliverySent:
		if evidence == DeliveryDelivered || evidence == DeliveryFailed {
			return evidence, true, false
		}
		return current, false, false
	case DeliveryDelivered, DeliveryFailed:
		return current, false,
			evidence == DeliveryDelivered || evidence == DeliveryFailed
	default:
		return current, false, false
	}
}

func isStop(body string) bool {
	switch strings.ToUpper(strings.TrimSpace(body)) {
	case "STOP", "STOPALL", "UNSUBSCRIBE", "CANCEL", "END", "QUIT":
		return true
	default:
		return false
	}
}

func isStart(body string) bool {
	switch strings.ToUpper(strings.TrimSpace(body)) {
	case "START", "UNSTOP":
		return true
	default:
		return false
	}
}

var courtesyReplies = map[string]bool{
	"ok": true, "okay": true, "k": true, "kk": true,
	"thanks": true, "thank you": true, "thank u": true, "thx": true, "ty": true, "tysm": true,
	"ok thanks": true, "ok thank you": true, "okay thanks": true, "okay thank you": true,
	"thanks so much": true, "thank you so much": true,
	"got it": true, "sounds good": true, "great": true, "great thanks": true,
	"perfect": true, "perfect thanks": true,
}

func isCourtesyReply(body string) bool {
	words := strings.FieldsFunc(strings.ToLower(body), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(words) == 0 {
		return body != "" && strings.Trim(body, " 👍🙏👌\u200d\ufe0f🏻🏼🏽🏾🏿") == ""
	}
	return courtesyReplies[strings.Join(words, " ")]
}

type officeText struct {
	found        bool
	staffSubject string
	stopJustSent bool
}

func lastOfficeText(ctx context.Context, tx pgx.Tx, threadID string, occurredAt time.Time) (officeText, error) {
	var text officeText
	var body string
	var recent bool
	err := tx.QueryRow(ctx, `
		SELECT CASE WHEN created_by_kind = $3 THEN COALESCE(created_by_subject, '') ELSE '' END,
			COALESCE(body, ''),
			created_at > $2::timestamptz - interval '10 minutes'
		FROM messaging_messages
		WHERE thread_id = $1
			AND direction = 'OUTBOUND'
			AND created_at <= $2
			AND created_at > $2::timestamptz - interval '24 hours'
		ORDER BY created_at DESC, id DESC
		LIMIT 1
	`, threadID, occurredAt, access.ActorHuman).Scan(&text.staffSubject, &body, &recent)
	if errors.Is(err, pgx.ErrNoRows) {
		return officeText{}, nil
	}
	if err != nil {
		return officeText{}, fmt.Errorf("find office text before reply: %w", err)
	}
	text.found = true
	text.stopJustSent = recent && isStop(body)
	return text, nil
}

func isBlockedSender(ctx context.Context, tx pgx.Tx, practiceID, phone string) (bool, error) {
	var blocked bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM messaging_blocked_senders
			WHERE practice_id = $1 AND phone = $2
		)
	`, practiceID, phone).Scan(&blocked); err != nil {
		return false, fmt.Errorf("check blocked sender: %w", err)
	}
	return blocked, nil
}

const MessageColumns = `
	message.id::text,
	thread.id::text,
	thread.practice_id::text,
	thread.location_id::text,
	location.name,
	thread.office_phone,
	thread.external_phone,
	COALESCE(thread.display_name, ''),
	COALESCE(thread.name_source, ''),
	thread.outbound_blocked,
	thread.created_at,
	thread.updated_at,
	message.direction,
	COALESCE(message.body, ''),
	message.sender,
	message.destination,
	message.delivery_state,
	COALESCE(message.safe_failure_code, ''),
	COALESCE(message.provider_message_id, ''),
	COALESCE(message.task_id::text, ''),
	COALESCE(message.retry_of_message_id::text, ''),
	COALESCE(message.created_by_kind, ''),
	COALESCE(message.created_by_subject, ''),
	(
		SELECT COALESCE(json_agg(json_build_object(
			'ID', attachment.id,
			'MessageID', attachment.message_id,
			'Direction', attachment.direction,
			'State', attachment.state,
			'FileName', attachment.file_name,
			'ContentType', attachment.content_type,
			'ByteSize', COALESCE(attachment.byte_size, 0),
			'CreatedAt', attachment.created_at,
			'UpdatedAt', attachment.updated_at
		) ORDER BY attachment.position), '[]')
		FROM messaging_attachments attachment
		WHERE attachment.message_id = message.id
	),
	message.created_at,
	message.updated_at,
	message.version`

func ScanMessage(row pgx.Row, extra ...any) (Message, error) {
	var result Message
	var createdByKind access.ActorKind
	var createdBySubject string
	destinations := append([]any{
		&result.ID,
		&result.Thread.ID,
		&result.Thread.PracticeID,
		&result.Thread.LocationID,
		&result.Thread.LocationName,
		&result.Thread.OfficePhone,
		&result.Thread.ExternalPhone,
		&result.Thread.DisplayName,
		&result.Thread.NameSource,
		&result.Thread.OutboundBlocked,
		&result.Thread.CreatedAt,
		&result.Thread.UpdatedAt,
		&result.Direction,
		&result.Body,
		&result.Sender,
		&result.Destination,
		&result.Delivery,
		&result.SafeFailureCode,
		&result.ProviderMessageID,
		&result.TaskID,
		&result.RetryOfMessageID,
		&createdByKind,
		&createdBySubject,
		&result.Attachments,
		&result.CreatedAt,
		&result.UpdatedAt,
		&result.Version,
	}, extra...)
	if err := row.Scan(destinations...); err != nil {
		return Message{}, err
	}
	if createdByKind != "" {
		result.CreatedBy = &ActorSnapshot{Kind: createdByKind, Subject: createdBySubject}
	}
	return result, nil
}

func loadMessageByIdempotency(
	ctx context.Context,
	tx pgx.Tx,
	practiceID string,
	actorSubject string,
	key string,
) (Message, []byte, error) {
	var fingerprint []byte
	result, err := ScanMessage(tx.QueryRow(ctx, `
		SELECT `+MessageColumns+`,
			command.input_fingerprint
		FROM messaging_provider_commands command
		JOIN messaging_messages message ON message.id = command.message_id
		JOIN messaging_threads thread ON thread.id = message.thread_id
		JOIN access_locations location
			ON location.practice_id = thread.practice_id
			AND location.id = thread.location_id
		WHERE command.practice_id = $1
			AND command.actor_subject = $2
			AND command.idempotency_key = $3
	`, practiceID, actorSubject, key), &fingerprint)
	return result, fingerprint, err
}

func loadMessage(
	ctx context.Context,
	tx pgx.Tx,
	messageID string,
) (Message, error) {
	result, err := ScanMessage(tx.QueryRow(ctx, `
		SELECT `+MessageColumns+`
		FROM messaging_messages message
		JOIN messaging_threads thread ON thread.id = message.thread_id
		JOIN access_locations location
			ON location.practice_id = thread.practice_id
			AND location.id = thread.location_id
		WHERE message.id = $1
		FOR SHARE OF message, thread
	`, messageID))
	if err != nil {
		return Message{}, fmt.Errorf("load Message: %w", err)
	}
	return result, nil
}

func loadNewAttempt(
	ctx context.Context,
	tx pgx.Tx,
	threadID string,
	originalMessageID string,
) (Message, error) {
	var attemptID string
	if err := tx.QueryRow(ctx, `
		SELECT id::text
		FROM messaging_messages
		WHERE thread_id = $1 AND retry_of_message_id = $2
		ORDER BY created_at, id
		LIMIT 1
	`, threadID, originalMessageID).Scan(&attemptID); err != nil {
		return Message{}, err
	}
	return loadMessage(ctx, tx, attemptID)
}

func loadThread(
	ctx context.Context,
	tx pgx.Tx,
	threadID string,
) (Thread, error) {
	var thread Thread
	if err := tx.QueryRow(ctx, `
		SELECT
			thread.id::text,
			thread.practice_id::text,
			thread.location_id::text,
			location.name,
			thread.office_phone,
			thread.external_phone,
			COALESCE(thread.display_name, ''),
			COALESCE(thread.name_source, ''),
			thread.outbound_blocked,
			thread.created_at,
			thread.updated_at
		FROM messaging_threads thread
		JOIN access_locations location
			ON location.practice_id = thread.practice_id
			AND location.id = thread.location_id
		WHERE thread.id = $1
		FOR SHARE OF thread
	`, threadID).Scan(
		&thread.ID,
		&thread.PracticeID,
		&thread.LocationID,
		&thread.LocationName,
		&thread.OfficePhone,
		&thread.ExternalPhone,
		&thread.DisplayName,
		&thread.NameSource,
		&thread.OutboundBlocked,
		&thread.CreatedAt,
		&thread.UpdatedAt,
	); err != nil {
		return Thread{}, fmt.Errorf("load Message Thread: %w", err)
	}
	return thread, nil
}

func normalizeSendCommand(command *SendCommand) {
	command.Identity.Subject = strings.TrimSpace(command.Identity.Subject)
	command.PracticeID = strings.TrimSpace(command.PracticeID)
	command.LocationID = strings.TrimSpace(command.LocationID)
	command.ThreadID = strings.TrimSpace(command.ThreadID)
	command.Destination = strings.TrimSpace(command.Destination)
	command.Body = strings.TrimSpace(command.Body)
	command.TaskID = strings.TrimSpace(command.TaskID)
	command.AttachmentID = strings.TrimSpace(command.AttachmentID)
	command.RetryOfMessageID = strings.TrimSpace(command.RetryOfMessageID)
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
}

func normalizePhone(value string) (string, error) {
	phone, err := contactcontext.NormalizePhone(value)
	if err != nil {
		return "", ErrInvalidInput
	}
	return phone, nil
}

func sendFingerprint(command SendCommand) ([32]byte, error) {
	encoded, err := json.Marshal(struct {
		ActorSubject     string `json:"actorSubject"`
		PracticeID       string `json:"practiceId"`
		LocationID       string `json:"locationId"`
		Destination      string `json:"destination"`
		Body             string `json:"body"`
		ThreadID         string `json:"threadId"`
		TaskID           string `json:"taskId"`
		AttachmentID     string `json:"attachmentId"`
		RetryOfMessageID string `json:"retryOfMessageId"`
	}{
		ActorSubject:     command.Identity.Subject,
		PracticeID:       command.PracticeID,
		LocationID:       command.LocationID,
		Destination:      command.Destination,
		Body:             command.Body,
		ThreadID:         command.ThreadID,
		TaskID:           command.TaskID,
		AttachmentID:     command.AttachmentID,
		RetryOfMessageID: command.RetryOfMessageID,
	})
	if err != nil {
		return [32]byte{}, fmt.Errorf("encode Message fingerprint: %w", err)
	}
	return sha256.Sum256(encoded), nil
}

func newOpaqueToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", fmt.Errorf("create provider callback token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}
