// Command api is the composition root of the HTTP process.
//
// Wiring lives here and nowhere else: infrastructure adapters are built, injected
// into use cases, and those use cases are handed to the delivery layer. No other
// file decides which implementation powers which port.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	authapp "github.com/niagga/aveniq/backend/internal/application/auth"
	billingapp "github.com/niagga/aveniq/backend/internal/application/billing"
	careapp "github.com/niagga/aveniq/backend/internal/application/care"
	clientapp "github.com/niagga/aveniq/backend/internal/application/client"
	clinicalapp "github.com/niagga/aveniq/backend/internal/application/clinical"
	insurerapp "github.com/niagga/aveniq/backend/internal/application/insurer"
	invitationapp "github.com/niagga/aveniq/backend/internal/application/invitation"
	landingapp "github.com/niagga/aveniq/backend/internal/application/landing"
	patientapp "github.com/niagga/aveniq/backend/internal/application/patient"
	pricingapp "github.com/niagga/aveniq/backend/internal/application/pricing"
	reportapp "github.com/niagga/aveniq/backend/internal/application/reports"
	scheduleapp "github.com/niagga/aveniq/backend/internal/application/schedule"
	signupapp "github.com/niagga/aveniq/backend/internal/application/signup"
	tenantapp "github.com/niagga/aveniq/backend/internal/application/tenant"
	userapp "github.com/niagga/aveniq/backend/internal/application/user"
	"github.com/niagga/aveniq/backend/internal/infrastructure/postgres"
	"github.com/niagga/aveniq/backend/internal/infrastructure/redisx"
	httpiface "github.com/niagga/aveniq/backend/internal/interfaces/http"
	"github.com/niagga/aveniq/backend/internal/platform/authn"
	"github.com/niagga/aveniq/backend/internal/platform/clock"
	"github.com/niagga/aveniq/backend/internal/platform/config"
	"github.com/niagga/aveniq/backend/internal/platform/idgen"
	"github.com/niagga/aveniq/backend/internal/platform/logging"
	"github.com/niagga/aveniq/backend/internal/platform/metrics"
)

// version is overridden at build time with:
//
//	go build -ldflags "-X main.version=$(git describe --tags --always)"
var version = "0.1.0-dev"

const (
	shutdownTimeout   = 20 * time.Second
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 60 * time.Second
	// accessTokenTTL is deliberately short: E1 has no access-token revocation, so
	// the only bound on a stolen token is its expiry (decision 5 of L11).
	accessTokenTTL = 15 * time.Minute
)

func main() {
	if err := run(); err != nil {
		slog.Error("api: fatal", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := logging.New(cfg.Env, cfg.LogLevel, "api")
	slog.SetDefault(logger)

	// The registry must exist before the router, and the scrape listener must be
	// an explicit opt-in: METRICS_ADDR unset instructs the process to publish
	// nothing, so a multi-tenant API never serves its own internals by default.
	requestMetrics := metrics.New()

	// A cancellation context tied to the signals a container runtime or a
	// developer sends is the only correct way to stop a server gracefully.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	redisClient, err := redisx.NewClient(ctx, cfg.RedisAddr)
	if err != nil {
		return err
	}
	defer func() { _ = redisClient.Close() }()

	// ─── Adapters → ports ───
	tenantRepository := postgres.NewTenantRepository(pool)
	userRepository := postgres.NewUserRepository(pool)
	invitationRepository := postgres.NewInvitationRepository(pool)
	sessionRepository := postgres.NewSessionRepository(pool)
	patientRepository := postgres.NewPatientRepository(pool)
	insurerRepository := postgres.NewInsurerRepository(pool)
	clientRepository := postgres.NewClientRepository(pool)
	tariffRepository := postgres.NewTariffRepository(pool)
	patientCatalog := postgres.NewPatientCatalog(pool)
	clinicalRepository := postgres.NewClinicalRepository(pool)
	scheduleRepository := postgres.NewScheduleRepository(pool)
	auditLog := postgres.NewAuditRepository(pool)
	transactor := postgres.NewTransactor(pool)
	clinicalGrantRepository := postgres.NewClinicalGrantRepository(pool)
	careAccess := careapp.NewAccess(patientRepository, clinicalGrantRepository)
	billingRepository := postgres.NewBillingRepository(pool)
	settlementRepository := postgres.NewSettlementRepository(pool)
	reportRepository := postgres.NewReportRepository(pool)
	savedReportRepository := postgres.NewSavedReportRepository(pool)
	landingRepository := postgres.NewLandingRepository(pool)
	tenantDomainRepository := postgres.NewTenantDomainRepository(pool)

	// ─── Authentication primitives ───
	hasher, err := authn.NewPasswordHasher(authn.DefaultArgon2idParams())
	if err != nil {
		return err
	}

	// The dummy hash is minted once, here, so the login path can spend the same
	// verification time for an address that does not exist.
	dummyHash, err := hasher.Hash(idgen.UUIDGenerator{}.NewID())
	if err != nil {
		return err
	}

	accessTokens, err := authn.NewAccessTokens([]byte(cfg.AccessTokenSecret), accessTokenTTL, time.Now)
	if err != nil {
		return err
	}

	loginUseCase, err := authapp.NewLoginUseCase(authapp.LoginDeps{
		Tenants:   tenantRepository,
		Users:     userRepository,
		Sessions:  sessionRepository,
		Scope:     transactor,
		Verifier:  hasher,
		Tokens:    accessTokens,
		Clock:     clock.New(),
		IDs:       idgen.UUIDGenerator{},
		DummyHash: dummyHash,
	})
	if err != nil {
		return err
	}

	// ─── Ports → use cases ───
	deps := httpiface.Deps{
		Logger:                 logger,
		ServiceVersion:         version,
		Signup:                 signupapp.NewUseCase(tenantRepository, userRepository, transactor, auditLog, clock.New(), idgen.UUIDGenerator{}, hasher),
		RateLimiter:            redisx.NewRateLimiter(redisClient),
		GetTenantByID:          tenantapp.NewGetByIDUseCase(tenantRepository),
		TrialExpired:           tenantapp.NewTrialExpiredUseCase(tenantRepository, clock.New()),
		PracticeStatus:         tenantapp.NewPracticeStatusUseCase(tenantRepository, clock.New()),
		Login:                  loginUseCase,
		CreatePatient:          patientapp.NewCreateUseCase(patientRepository, clientRepository, insurerRepository, patientCatalog, transactor, clock.New(), idgen.UUIDGenerator{}),
		ListClients:            clientapp.NewListUseCase(clientRepository, transactor),
		GetClient:              clientapp.NewGetUseCase(clientRepository, transactor),
		CreateClient:           clientapp.NewCreateUseCase(clientRepository, patientCatalog, transactor, clock.New(), idgen.UUIDGenerator{}),
		UpdateClient:           clientapp.NewUpdateUseCase(clientRepository, patientCatalog, transactor, clock.New()),
		DeactivateClient:       clientapp.NewDeactivateUseCase(clientRepository, transactor, clock.New()),
		ActivateClient:         clientapp.NewActivateUseCase(clientRepository, transactor, clock.New()),
		UpdatePatient:          patientapp.NewUpdateUseCase(patientRepository, clientRepository, insurerRepository, patientCatalog, transactor, clock.New(), careAccess),
		ListInsurers:           insurerapp.NewListUseCase(insurerRepository, transactor),
		CreateInsurer:          insurerapp.NewCreateUseCase(insurerRepository, transactor, clock.New(), idgen.UUIDGenerator{}),
		UpdateInsurer:          insurerapp.NewUpdateUseCase(insurerRepository, transactor, clock.New()),
		DeactivateInsurer:      insurerapp.NewDeactivateUseCase(insurerRepository, transactor, clock.New()),
		ActivateInsurer:        insurerapp.NewActivateUseCase(insurerRepository, transactor, clock.New()),
		ListTariffs:            pricingapp.NewListUseCase(tariffRepository, transactor),
		CreateTariff:           pricingapp.NewCreateUseCase(tariffRepository, insurerRepository, transactor, clock.New(), idgen.UUIDGenerator{}),
		UpdateTariff:           pricingapp.NewUpdateUseCase(tariffRepository, transactor, clock.New()),
		DeleteTariff:           pricingapp.NewDeleteUseCase(tariffRepository, transactor),
		DeactivatePatient:      patientapp.NewDeactivateUseCase(patientRepository, clientRepository, transactor, clock.New(), careAccess),
		ActivatePatient:        patientapp.NewActivateUseCase(patientRepository, clientRepository, transactor, clock.New(), careAccess),
		GetPatient:             patientapp.NewGetUseCase(clientRepository, transactor, careAccess),
		ListPatients:           patientapp.NewListUseCase(patientRepository, clientRepository, transactor),
		GetClinicalRecord:      clinicalapp.NewGetRecordUseCase(clinicalRepository, transactor, auditLog, careAccess),
		SaveClinicalRecord:     clinicalapp.NewSaveRecordUseCase(clinicalRepository, transactor, auditLog, clock.New(), idgen.UUIDGenerator{}, careAccess),
		ListClinicalNotes:      clinicalapp.NewListNotesUseCase(clinicalRepository, transactor, auditLog, careAccess),
		AddClinicalNote:        clinicalapp.NewAddNoteUseCase(clinicalRepository, transactor, auditLog, clock.New(), idgen.UUIDGenerator{}, careAccess),
		CreateAppointment:      scheduleapp.NewCreateAppointmentUseCase(scheduleRepository, transactor, clock.New(), idgen.UUIDGenerator{}, careAccess),
		ListAppointments:       scheduleapp.NewListAppointmentsUseCase(scheduleRepository, transactor),
		AttendAppointment:      scheduleapp.NewAttendAppointmentUseCase(scheduleRepository, transactor, clock.New()),
		CancelAppointment:      scheduleapp.NewCancelAppointmentUseCase(scheduleRepository, transactor, clock.New()),
		RescheduleAppointment:  scheduleapp.NewRescheduleAppointmentUseCase(scheduleRepository, transactor, clock.New(), auditLog),
		CreateSeries:           scheduleapp.NewCreateSeriesUseCase(scheduleRepository, tenantRepository, transactor, clock.New(), idgen.UUIDGenerator{}, careAccess),
		AssignTreating:         careapp.NewAssignTreatingUseCase(patientRepository, userRepository, transactor, auditLog, clock.New(), careAccess),
		GrantClinical:          careapp.NewGrantClinicalUseCase(clinicalGrantRepository, userRepository, transactor, auditLog, clock.New(), idgen.UUIDGenerator{}, careAccess),
		ListGrants:             careapp.NewListGrantsUseCase(clinicalGrantRepository, transactor, careAccess),
		RevokeGrant:            careapp.NewRevokeGrantUseCase(clinicalGrantRepository, transactor, auditLog, clock.New(), careAccess),
		IssueVoucher:           billingapp.NewIssueUseCase(billingRepository, clientRepository, tenantRepository, transactor, auditLog, clock.New(), idgen.UUIDGenerator{}),
		VoidVoucher:            billingapp.NewVoidUseCase(billingRepository, transactor, auditLog, clock.New()),
		GetVoucher:             billingapp.NewGetUseCase(billingRepository, transactor),
		ListVouchers:           billingapp.NewListUseCase(billingRepository, transactor),
		SearchSubjects:         billingapp.NewSearchSubjectsUseCase(billingRepository, transactor),
		PatientSessions:        billingapp.NewPatientSessionsUseCase(billingRepository, tariffRepository, tenantRepository, transactor),
		UnbilledSessions:       billingapp.NewUnbilledUseCase(billingRepository, transactor),
		Professionals:          billingapp.NewProfessionalsUseCase(billingRepository, transactor),
		SettlementInsurers:     billingapp.NewSettlementInsurersUseCase(settlementRepository, transactor),
		PreviewSettlement:      billingapp.NewSettlementPreviewUseCase(settlementRepository, tariffRepository, tenantRepository, transactor),
		ListSettlements:        billingapp.NewListSettlementsUseCase(settlementRepository, transactor),
		GetSettlement:          billingapp.NewGetSettlementUseCase(settlementRepository, transactor),
		IssueSettlement:        billingapp.NewIssueSettlementUseCase(settlementRepository, tariffRepository, tenantRepository, transactor, auditLog, clock.New(), idgen.UUIDGenerator{}),
		VoidSettlement:         billingapp.NewVoidSettlementUseCase(settlementRepository, transactor, auditLog, clock.New()),
		BillingReport:          billingapp.NewReportUseCase(reportRepository, tariffRepository, tenantRepository, transactor),
		ListSavedReports:       reportapp.NewListUseCase(savedReportRepository, transactor),
		CreateSavedReport:      reportapp.NewCreateUseCase(savedReportRepository, transactor, clock.New(), idgen.UUIDGenerator{}),
		UpdateSavedReport:      reportapp.NewUpdateUseCase(savedReportRepository, transactor, clock.New()),
		PublicLanding:          landingapp.NewPublicUseCase(tenantRepository, tenantDomainRepository, landingRepository, transactor, cfg.BaseDomain),
		GetLanding:             landingapp.NewGetUseCase(tenantRepository, landingRepository, transactor),
		UpdateLanding:          landingapp.NewUpdateUseCase(tenantRepository, landingRepository, transactor, auditLog, clock.New()),
		GetPracticeFiscal:      tenantapp.NewGetFiscalUseCase(tenantRepository),
		UpdatePracticeFiscal:   tenantapp.NewUpdateFiscalUseCase(tenantRepository, patientCatalog, transactor, auditLog, clock.New()),
		DeleteSavedReport:      reportapp.NewDeleteUseCase(savedReportRepository, transactor),
		UpdateSeries:           scheduleapp.NewUpdateSeriesUseCase(scheduleRepository, tenantRepository, transactor, clock.New(), idgen.UUIDGenerator{}),
		CancelSeries:           scheduleapp.NewCancelSeriesUseCase(scheduleRepository, transactor, clock.New()),
		ListUsers:              userapp.NewListUseCase(userRepository, transactor),
		GetUser:                userapp.NewGetUseCase(userRepository, transactor),
		ChangeUserRole:         userapp.NewChangeRoleUseCase(userRepository, transactor, auditLog, clock.New()),
		DeactivateUser:         userapp.NewDeactivateUseCase(userRepository, transactor, auditLog, clock.New()),
		ActivateUser:           userapp.NewActivateUseCase(userRepository, transactor, auditLog, clock.New()),
		CreateInvitation:       invitationapp.NewCreateUseCase(invitationRepository, userRepository, transactor, auditLog, clock.New(), idgen.UUIDGenerator{}),
		ListPendingInvitations: invitationapp.NewListPendingUseCase(invitationRepository, transactor, clock.New()),
		RevokeInvitation:       invitationapp.NewRevokeUseCase(invitationRepository, transactor, auditLog),
		PreviewInvitation:      invitationapp.NewPreviewUseCase(invitationRepository, transactor, clock.New(), tenantapp.NewTrialExpiredUseCase(tenantRepository, clock.New())),
		AcceptInvitation:       invitationapp.NewAcceptUseCase(invitationRepository, userRepository, transactor, auditLog, clock.New(), idgen.UUIDGenerator{}, hasher, tenantapp.NewTrialExpiredUseCase(tenantRepository, clock.New())),
		Refresh: authapp.NewRefreshUseCase(authapp.RefreshDeps{
			Users:    userRepository,
			Sessions: sessionRepository,
			Scope:    transactor,
			Tokens:   accessTokens,
			Clock:    clock.New(),
			IDs:      idgen.UUIDGenerator{},
		}),
		Logout: authapp.NewLogoutUseCase(authapp.LogoutDeps{
			Sessions: sessionRepository,
			Scope:    transactor,
			Clock:    clock.New(),
		}),
		AccessTokens: accessTokens,
		// The refresh grant is a browser cookie: HttpOnly so JavaScript cannot read
		// it, and Secure everywhere except the local plain-HTTP loopback.
		RefreshCookie: httpiface.DefaultRefreshCookieConfig(authapp.RefreshSessionTTL, !cfg.IsDevelopment()),
		Metrics:       requestMetrics,
		ReadyChecks: []httpiface.ReadyCheck{
			{Name: "postgres", Check: pool.Ping},
			{Name: "redis", Check: func(ctx context.Context) error { return redisClient.Ping(ctx).Err() }},
		},
	}

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpiface.NewRouter(deps),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	serveErr := make(chan error, 1)

	// The scrape listener is a separate process surface: another socket, another
	// mux, serving only /metrics from the same registry. A failed bind or serve
	// fails the process like the public server does — an operator who asked for
	// metrics must not unknowingly run without them.
	var scrapeServer *http.Server
	if cfg.MetricsAddr != "" {
		scrapeServer = metrics.Server(cfg.MetricsAddr, requestMetrics)
		go func() {
			logger.Info("api: metrics listening", slog.String("addr", cfg.MetricsAddr))
			if err := scrapeServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				serveErr <- fmt.Errorf("api: metrics server failed: %w", err)
			}
		}()
	}

	go func() {
		logger.Info("api: listening",
			slog.String("addr", cfg.HTTPAddr),
			slog.String("env", string(cfg.Env)),
			slog.String("version", version),
		)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()

	select {
	case err := <-serveErr:
		return fmt.Errorf("api: server failed: %w", err)
	case <-ctx.Done():
		logger.Info("api: shutdown requested")
	}

	// A fresh context: the signal context is already cancelled, and the shutdown
	// itself still needs time to drain in-flight requests.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("api: graceful shutdown failed: %w", err)
	}

	// The scrape listener owes in-flight requests none: a scrape is bounded by
	// its own timeouts, and it shares the same shutdown window so the process
	// does not leave a half-open socket behind.
	if scrapeServer != nil {
		scrapeCtx, scrapeCancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer scrapeCancel()
		if err := scrapeServer.Shutdown(scrapeCtx); err != nil {
			return fmt.Errorf("api: metrics server shutdown failed: %w", err)
		}
	}

	logger.Info("api: stopped")
	return nil
}
