package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
	"github.com/chasef07/acuity_product/backend/internal/app"
	"github.com/chasef07/acuity_product/backend/internal/authn"
	"github.com/chasef07/acuity_product/backend/internal/httpapi"
	"github.com/chasef07/acuity_product/backend/internal/humancalling"
	"github.com/chasef07/acuity_product/backend/internal/insurance"
	"github.com/chasef07/acuity_product/backend/internal/interaction"
	"github.com/chasef07/acuity_product/backend/internal/knowledge"
	"github.com/chasef07/acuity_product/backend/internal/messaging"
	"github.com/chasef07/acuity_product/backend/internal/migrations"
	"github.com/chasef07/acuity_product/backend/internal/observability"
	productpostgres "github.com/chasef07/acuity_product/backend/internal/postgres"
	"github.com/chasef07/acuity_product/backend/internal/realtime"
	"github.com/chasef07/acuity_product/backend/internal/work"
	"github.com/chasef07/acuity_product/backend/internal/worker"
	"github.com/chasef07/acuity_product/backend/internal/workspace"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if err := run(); err != nil {
		logger.Error("runtime_stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	config, err := app.LoadConfig(os.Getenv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	revision := os.Getenv("K_REVISION")
	if revision == "" {
		revision = "local"
	}
	observer := observability.NewLogger(
		observability.RuntimeRole(config.Role),
		revision,
		slog.Default(),
	)
	pool, err := openPool(ctx, config, observer)
	if err != nil {
		return err
	}
	defer pool.Close()
	go reportMetrics(ctx, pool, observer)
	database, err := productpostgres.NewExecutor(pool, productpostgres.ExecutorConfig{
		AcquireTimeout:   config.AcquireTimeout,
		OperationTimeout: config.OperationTimeout,
		StatementTimeout: config.StatementTimeout,
	}, observer)
	if err != nil {
		return err
	}

	slog.Info("runtime_starting",
		"role", config.Role,
		"pool_max", config.PoolMax,
		"acquire_timeout_ms", config.AcquireTimeout.Milliseconds(),
		"operation_timeout_ms", config.OperationTimeout.Milliseconds(),
		"statement_timeout_ms", config.StatementTimeout.Milliseconds(),
	)
	switch config.Role {
	case app.RoleMigrate:
		return runMigrate(ctx, config, pool)
	case app.RoleWorker:
		return runWorker(ctx, config, pool, database, observer)
	case app.RoleProviderIngress:
		calling := humancalling.New(
			database,
			nil,
			nil,
			humanCallingConfig(config, observer),
			nil,
		)
		attachmentStore, err := newAttachmentStore(config)
		if err != nil {
			return err
		}
		messages := messaging.New(
			database,
			nil,
			nil,
			nil,
			messaging.Config{
				WebhookPublicKeys: config.Messaging.WebhookPublicKeys,
				AttachmentStore:   attachmentStore,
				MediaSigningKey:   config.Messaging.MediaSigningKey,
			},
			nil,
		)
		handler, err := httpapi.NewProviderIngress(httpapi.Config{
			AllowedOrigins: config.BrowserOrigins,
			AcquireTimeout: config.AcquireTimeout,
			RequestTimeout: config.AcquireTimeout + config.OperationTimeout,
			Observer:       observer,
		}, pool, calling, messages)
		if err != nil {
			return err
		}
		return serve(ctx, config, handler)
	case app.RolePortalAPI, app.RoleRealtime:
		return runAuthorizedHTTP(ctx, config, pool, database, observer)
	default:
		return fmt.Errorf("unsupported runtime role %q", config.Role)
	}
}

func openPool(
	ctx context.Context,
	config app.Config,
	observer observability.Observer,
) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(config.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	poolConfig.MaxConns = config.PoolMax
	poolConfig.MinConns = 0
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	poolConfig.MaxConnLifetime = 30 * time.Minute
	poolConfig.MaxConnLifetimeJitter = 5 * time.Minute
	poolConfig.ConnConfig.ConnectTimeout = config.AcquireTimeout
	poolConfig.ConnConfig.Tracer = observability.NewPoolTracer(observer)
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("open database pool: %w", err)
	}
	return pool, nil
}

func reportMetrics(
	ctx context.Context,
	pool *pgxpool.Pool,
	observer observability.Observer,
) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	report := func() {
		stat := pool.Stat()
		observability.Record(observer, observability.DatabasePoolState(
			stat.AcquiredConns(),
			stat.IdleConns(),
			stat.MaxConns(),
		))
	}
	for {
		select {
		case <-ctx.Done():
			report()
			return
		case <-ticker.C:
			report()
		}
	}
}

func runAuthorizedHTTP(
	ctx context.Context,
	config app.Config,
	pool *pgxpool.Pool,
	database productpostgres.Database,
	observer observability.Observer,
) error {
	accessModule := access.New(database, nil)
	authenticator, err := authn.NewJWKSAuthenticator(authn.JWKSConfig{
		URL:      config.JWKSURL,
		Issuer:   config.AuthIssuer,
		Audience: config.APIAudience,
	})
	if err != nil {
		return err
	}

	var handler http.Handler
	if config.Role == app.RoleRealtime {
		hub, err := realtime.New(realtime.Config{
			DatabaseURL:          config.DatabaseURL,
			AccessTimeout:        config.AcquireTimeout,
			HeartbeatInterval:    config.Realtime.Heartbeat,
			StreamLifetime:       config.Realtime.Lifetime,
			StreamLifetimeJitter: config.Realtime.LifetimeJitter,
			RevalidateInterval:   config.Realtime.Revalidate,
			ReconnectMin:         config.Realtime.ReconnectMin,
			ReconnectMax:         config.Realtime.ReconnectMax,
			Observer:             observer,
		}, accessModule)
		if err != nil {
			return err
		}
		go hub.Run(ctx)
		handler, err = httpapi.NewRealtime(httpapi.Config{
			AllowedOrigins: config.BrowserOrigins,
			AcquireTimeout: config.AcquireTimeout,
			RequestTimeout: config.AcquireTimeout + config.OperationTimeout,
			Observer:       observer,
		}, pool, httpapi.RealtimeDependencies{
			Access:        accessModule,
			Authenticator: authenticator,
			Events:        hub,
		})
		if err != nil {
			return err
		}
	} else {
		provider, err := newTelnyxProvider(config)
		if err != nil {
			return err
		}
		attachmentStore, err := newAttachmentStore(config)
		if err != nil {
			return err
		}
		callingConfig := humanCallingConfig(config, observer)
		callingConfig.RecordingAudioProvider = provider
		calling := humancalling.New(
			database,
			accessModule,
			provider,
			callingConfig,
			nil,
		)
		workModule := work.New(database, accessModule, nil)
		messages := messaging.New(
			database,
			accessModule,
			workModule,
			nil,
			messaging.Config{AttachmentStore: attachmentStore},
			nil,
		)
		agentCapabilities := []access.ServiceCapability{
			access.ServiceCapabilityCreateTask,
			access.ServiceCapabilityHumanHandoff,
			access.ServiceCapabilityIngestAIInteraction,
			access.ServiceCapabilityReadKnowledge,
		}
		credentials := []access.ServiceCredential{
			{
				Token: config.Service.AbitaEyeGroup.Token,
				Identity: access.ServiceIdentity{
					Subject:       config.Service.AbitaEyeGroup.Subject,
					PracticeID:    config.Service.AbitaEyeGroup.PracticeID,
					LocationScope: access.LocationScopeAll,
					Capabilities:  agentCapabilities,
				},
			},
		}
		if middleware := config.Service.AbitaEyeGroupMiddleware; middleware != nil {
			credentials = append(credentials, access.ServiceCredential{
				Token: middleware.Token,
				Identity: access.ServiceIdentity{
					Subject:       middleware.Subject,
					PracticeID:    middleware.PracticeID,
					LocationScope: access.LocationScopeAll,
					Capabilities:  []access.ServiceCapability{access.ServiceCapabilityReadInsurance},
				},
			})
		}
		serviceAuth, err := access.NewServiceAuthenticator(credentials...)
		if err != nil {
			return err
		}
		knowledgeModule, err := knowledge.New(database, accessModule)
		if err != nil {
			return err
		}
		var rules *insurance.MiddlewareClient
		if config.Middleware.BaseURL != "" {
			if rules, err = insurance.NewMiddlewareClient(config.Middleware.BaseURL, config.Middleware.APISecret, nil); err != nil {
				return err
			}
		}
		insuranceRevisions, err := insurance.NewRevisions(database, accessModule, rules)
		if err != nil {
			return err
		}
		signUpCallers := httpapi.NewSignUpEligibilityAuthorizer(
			config.APIAudience,
			config.SignUpEligibility.AllowedServiceAccount,
		)
		if !signUpCallers.Enforced() {
			slog.Warn("sign_up_eligibility_caller_enforcement_off")
		}
		handler, err = httpapi.NewPortal(httpapi.Config{
			AllowedOrigins: config.BrowserOrigins,
			AcquireTimeout: config.AcquireTimeout,
			RequestTimeout: config.AcquireTimeout + config.OperationTimeout,
			Observer:       observer,
		}, pool, httpapi.PortalDependencies{
			Access:               accessModule,
			Authenticator:        authenticator,
			Calling:              calling,
			Interactions:         interaction.New(database, accessModule, nil),
			Messaging:            messages,
			Work:                 workModule,
			Workspace:            workspace.New(database, accessModule),
			Knowledge:            knowledgeModule,
			InsuranceRevisions:   insuranceRevisions,
			ServiceAuthenticator: serviceAuth,
			SignUpCallers:        signUpCallers,
		})
		if err != nil {
			return err
		}
	}
	return serve(ctx, config, handler)
}

func runWorker(
	ctx context.Context,
	config app.Config,
	pool *pgxpool.Pool,
	database productpostgres.Database,
	observer observability.Observer,
) error {
	pingContext, cancel := context.WithTimeout(ctx, config.AcquireTimeout)
	err := pool.Ping(pingContext)
	cancel()
	if err != nil {
		return fmt.Errorf("worker database dependency: %w", err)
	}

	provider, err := newTelnyxProvider(config)
	if err != nil {
		return err
	}
	attachmentStore, err := newAttachmentStore(config)
	if err != nil {
		return err
	}
	accessModule := access.New(database, nil)
	callingConfig := humanCallingConfig(config, observer)
	calling := humancalling.New(
		database,
		accessModule,
		provider,
		callingConfig,
		nil,
	)
	messagingProvider, err := newTelnyxMessagingProvider(config)
	if err != nil {
		return err
	}
	tasks := work.New(database, accessModule, nil)
	messages := messaging.New(
		database,
		accessModule,
		tasks,
		messagingProvider,
		messaging.Config{
			AttachmentStore:    attachmentStore,
			MediaPublicBaseURL: config.Messaging.MediaPublicBaseURL,
			MediaSigningKey:    config.Messaging.MediaSigningKey,
			Observer:           observer,
		},
		nil,
	)
	if err := calling.ReconcileCredentials(ctx); err != nil {
		return fmt.Errorf("initial calling credential reconciliation: %w", err)
	}
	interactions := interaction.New(database, accessModule, nil)
	runner, err := worker.New(productionWorkerConfig(config.AcquireTimeout, config.HumanCalling.CredentialReconcile), calling, messages, interactions, tasks, pool)
	if err != nil {
		return err
	}
	go listenForWorkerWake(ctx, config.DatabaseURL, runner, workerWakeCheckInterval)
	slog.Info("runtime_ready", "role", config.Role)
	return runner.Run(ctx)
}

const (
	productionProviderCommandWorkers = 10
	productionReceiptWorkers         = 4
)

func productionWorkerConfig(acquireTimeout, credentialInterval time.Duration) worker.Config {
	return worker.Config{
		WorkInterval:                  250 * time.Millisecond,
		WorkTimeout:                   10 * time.Second,
		CredentialInterval:            credentialInterval,
		CredentialTimeout:             acquireTimeout,
		HealthInterval:                30 * time.Second,
		HealthTimeout:                 acquireTimeout,
		MetricInterval:                30 * time.Second,
		MetricTimeout:                 acquireTimeout,
		ReceiptBatchSize:              8,
		ReceiptWorkers:                productionReceiptWorkers,
		RecoveryAndMessagingBatchSize: 1,
		ProviderCommandBatchSize:      8,
		CommandWorkers:                productionProviderCommandWorkers,
		IdleBackoffMax:                2 * time.Second,
		ErrorBackoffMin:               250 * time.Millisecond,
		ErrorBackoffMax:               10 * time.Second,
		QuietAfter:                    2 * time.Minute,
		QuietInterval:                 5 * time.Second,
	}
}

func newTelnyxProvider(config app.Config) (*humancalling.TelnyxAdapter, error) {
	return humancalling.NewTelnyxAdapter(humancalling.TelnyxConfig{
		APIKey:  config.HumanCalling.TelnyxAPIKey,
		BaseURL: config.HumanCalling.TelnyxAPIBaseURL,
	})
}

func newTelnyxMessagingProvider(
	config app.Config,
) (*messaging.TelnyxAdapter, error) {
	return messaging.NewTelnyxAdapter(messaging.TelnyxConfig{
		APIKey:         config.HumanCalling.TelnyxAPIKey,
		BaseURL:        config.HumanCalling.TelnyxAPIBaseURL,
		WebhookBaseURL: config.Messaging.WebhookBaseURL,
	})
}

func newAttachmentStore(
	config app.Config,
) (*messaging.FileAttachmentStore, error) {
	return messaging.NewFileAttachmentStore(
		config.Messaging.AttachmentDirectory,
	)
}

func humanCallingConfig(
	config app.Config,
	observer observability.Observer,
) humancalling.Config {
	return humancalling.Config{
		HandoffSIPDomain:       config.HumanCalling.HandoffSIPDomain,
		StaffSIPDomain:         config.HumanCalling.StaffSIPDomain,
		RingWindowDuration:     config.HumanCalling.RingWindowDuration,
		HandoffTokenKey:        config.HumanCalling.HandoffTokenKey,
		LeaseDuration:          config.HumanCalling.LeaseDuration,
		ReadinessGrace:         config.HumanCalling.ReadinessGrace,
		CallControlID:          config.HumanCalling.CallControlID,
		CredentialConnectionID: config.HumanCalling.CredentialConnectionID,
		FromNumber:             config.HumanCalling.FromNumber,
		RingbackURL:            config.HumanCalling.RingbackURL,
		PlaybackSigningKey:     config.HumanCalling.PlaybackSigningKey,
		WebhookPublicKeys:      config.HumanCalling.WebhookPublicKeys,
		Observer:               observer,
	}
}

func runMigrate(
	ctx context.Context,
	config app.Config,
	pool *pgxpool.Pool,
) error {
	if err := migrations.Apply(ctx, pool); err != nil {
		return err
	}
	if err := migrations.ApplyRuntimeGrants(ctx, pool); err != nil {
		return err
	}
	if config.ProvisioningInput == "" {
		slog.Info("migrations_applied", "provisioning", false)
		return nil
	}

	inputFile, err := os.Open(config.ProvisioningInput)
	if err != nil {
		return fmt.Errorf("open provisioning input: %w", err)
	}
	defer inputFile.Close()
	var input access.Provisioning
	decoder := json.NewDecoder(inputFile)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return fmt.Errorf("decode provisioning input: %w", err)
	}
	var roster work.ResponsibilityProvision
	if config.ResponsibilitiesInput != "" {
		rosterFile, err := os.Open(config.ResponsibilitiesInput)
		if err != nil {
			return fmt.Errorf("open responsibilities input: %w", err)
		}
		defer rosterFile.Close()
		rosterDecoder := json.NewDecoder(rosterFile)
		rosterDecoder.DisallowUnknownFields()
		if err := rosterDecoder.Decode(&roster); err != nil {
			return fmt.Errorf("decode responsibilities input: %w", err)
		}
	}
	output, err := os.OpenFile(
		config.ProvisioningOutput,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0o600,
	)
	if err != nil {
		return fmt.Errorf("create provisioning output: %w", err)
	}
	keepOutput := false
	defer func() {
		_ = output.Close()
		if !keepOutput {
			_ = os.Remove(config.ProvisioningOutput)
		}
	}()
	messageLocations := make([]messaging.LocationProvision, 0)
	for _, practice := range input.Practices {
		for _, location := range practice.Locations {
			if location.MessagingSender == "" &&
				location.MessagingProfileID == "" {
				continue
			}
			messageLocations = append(
				messageLocations,
				messaging.LocationProvision{
					PracticeKey:        practice.Key,
					LocationKey:        location.Key,
					Sender:             location.MessagingSender,
					MessagingProfileID: location.MessagingProfileID,
					Active:             location.MessagingActive,
				},
			)
		}
	}
	voiceLocations := make([]humancalling.LocationVoiceProvision, 0)
	ringGroups := make([]humancalling.LocationRingGroupProvision, 0)
	voiceFallbacks := make([]humancalling.OutboundVoiceFallbackProvision, 0, len(input.Practices))
	for _, practice := range input.Practices {
		voiceFallbacks = append(voiceFallbacks, humancalling.OutboundVoiceFallbackProvision{
			PracticeKey: practice.Key,
			LocationKey: practice.OutboundVoiceFallbackLocationKey,
		})
		for _, location := range practice.Locations {
			if location.InboundRingEmails != nil {
				ringGroups = append(ringGroups, humancalling.LocationRingGroupProvision{
					PracticeKey: practice.Key, LocationKey: location.Key,
					MemberEmails: location.InboundRingEmails,
				})
			}
			if location.VoiceNumber == "" {
				if location.VoicemailGreeting != "" || location.AfterHoursVoicemailGreeting != "" {
					return fmt.Errorf(
						"location %q has a voicemail greeting without a voice number",
						location.Key,
					)
				}
				continue
			}
			enabled := true
			if location.VoiceEnabled != nil {
				enabled = *location.VoiceEnabled
			}
			voiceLocations = append(
				voiceLocations,
				humancalling.LocationVoiceProvision{
					PracticeKey:                 practice.Key,
					LocationKey:                 location.Key,
					Number:                      location.VoiceNumber,
					Enabled:                     enabled,
					VoicemailGreeting:           location.VoicemailGreeting,
					AfterHoursVoicemailGreeting: location.AfterHoursVoicemailGreeting,
				},
			)
		}
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin atomic provisioning: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	accessModule := access.New(pool, nil)
	provisioned, err := accessModule.ProvisionInTx(ctx, tx, input)
	if err != nil {
		return err
	}
	if err := messaging.New(pool, nil, nil, nil, messaging.Config{}, nil).
		ProvisionInTx(ctx, tx, messageLocations); err != nil {
		return err
	}
	callingModule := humancalling.New(pool, accessModule, nil, humancalling.Config{}, nil)
	if err := callingModule.ProvisionLocationRingGroupsInTx(ctx, tx, ringGroups, input.RequestedBy); err != nil {
		return err
	}
	if err := callingModule.ProvisionLocationVoicesInTx(ctx, tx, voiceLocations); err != nil {
		return err
	}
	if err := callingModule.ProvisionOutboundVoiceFallbacksInTx(ctx, tx, voiceFallbacks); err != nil {
		return err
	}
	result := struct {
		access.Provisioned
		Responsibilities *work.ResponsibilityReport `json:"responsibilities,omitempty"`
	}{Provisioned: provisioned}
	logged := []any{"provisioning", true, "access_grant_count", provisioned.AccessGrantCount}
	if config.ResponsibilitiesInput != "" {
		report, err := work.New(pool, accessModule, nil).ProvisionResponsibilitiesInTx(ctx, tx, roster)
		if err != nil {
			return fmt.Errorf("provision task responsibilities: %w", err)
		}
		result.Responsibilities = &report
		logged = append(logged,
			"responsibilities_applied", report.Applied,
			"responsibilities_unmatched", len(report.Unmatched),
			"responsibilities_coverage_gaps", len(report.CoverageGaps),
		)
	}
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(result); err != nil {
		return fmt.Errorf("write provisioning output: %w", err)
	}
	if err := output.Sync(); err != nil {
		return fmt.Errorf("sync provisioning output: %w", err)
	}
	if err := output.Close(); err != nil {
		return fmt.Errorf("close provisioning output: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit atomic provisioning: %w", err)
	}
	keepOutput = true
	slog.Info("migrations_applied", logged...)
	return nil
}

func serve(ctx context.Context, config app.Config, handler http.Handler) error {
	server := &http.Server{
		Addr:              ":" + strconv.Itoa(config.HTTPPort),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if config.Role == app.RoleRealtime {
		server.WriteTimeout = 0
	}
	errorChannel := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errorChannel <- err
			return
		}
		errorChannel <- nil
	}()
	slog.Info("runtime_ready", "role", config.Role, "port", config.HTTPPort)

	select {
	case err := <-errorChannel:
		return err
	case <-ctx.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownContext)
	}
}
