package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"ecox/config"
	"ecox/internal/controller"
	"ecox/internal/job"
	"ecox/internal/otlp"
	"ecox/internal/repository"
	"ecox/internal/service"
	pkghttp "ecox/pkg/http"
	"ecox/pkg/logger"
	"ecox/pkg/mailer"
	"ecox/pkg/postgres"

	"github.com/google/uuid"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	level := slog.LevelInfo
	switch cfg.Log.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	log := logger.NewSlog(level, cfg.Log.Format)

	// Neo4j
	driver, err := neo4j.NewDriverWithContext(
		cfg.Neo4j.URI,
		neo4j.BasicAuth(cfg.Neo4j.User, cfg.Neo4j.Password, ""),
	)
	if err != nil {
		log.Error("failed to create neo4j driver", "err", err)
		os.Exit(1)
	}
	defer driver.Close(nil)

	// PostgreSQL
	pgPool, err := postgres.NewPool(cfg.Postgres.DSN)
	if err != nil {
		log.Error("failed to connect to postgres", "err", err)
		os.Exit(1)
	}
	defer pgPool.Close()

	// Repositories
	nodeRepo := &repository.NodeRepository{Driver: driver, Log: log}
	systemRepo := &repository.SystemRepository{Driver: driver, Log: log}
	userRepo := &repository.UserRepository{Pool: pgPool, Log: log}
	passwordRepo := &repository.PasswordRepository{Pool: pgPool, Log: log}
	otlpRepo := &repository.OTLPRepository{Driver: driver, Log: log}

	// Ensure the OTLP system node exists in Neo4j
	otlpSystemID := cfg.OTLP.SystemID
	if otlpSystemID == "" {
		otlpSystemID = uuid.NewSHA1(uuid.NameSpaceURL, []byte("ecox:otlp:system")).String()
	}
	if err := otlpRepo.EnsureSystem(otlpSystemID, "OTLP"); err != nil {
		log.Error("failed to ensure otlp system", "err", err)
		os.Exit(1)
	}

	// Services
	nodeSvc := service.NewNodeService(nodeRepo, log)
	systemSvc := service.NewSystemService(systemRepo, log)
	m := mailer.New(cfg.Email.Host, cfg.Email.Port, cfg.Email.User, cfg.Email.Password, cfg.Email.From)
	userSvc := service.NewUserService(userRepo, m, cfg.App.BaseURL, log)
	authSvc := service.NewAuthService(
		userRepo, passwordRepo,
		cfg.JWT.Secret, cfg.JWT.ExpiryHours,
		cfg.Auth.Pepper,
		log,
	)

	// Async dispatcher
	dispatcher := job.NewChannelDispatcher(100, log)
	dispatcher.Start(context.Background())

	// OTLP span handler — enqueues an IngestTraceJob per export batch
	spanHandler := func(spans []*tracepb.ResourceSpans) {
		dispatcher.Dispatch(job.NewIngestTraceJob(spans, otlpRepo, otlpSystemID, log))
	}

	// OTLP gRPC server (:4317) — non-blocking
	grpcSrv := otlp.NewGRPCServer(spanHandler, log)
	go func() {
		if err := grpcSrv.ListenAndServe(cfg.OTLP.GRPCAddr); err != nil {
			log.Error("otlp grpc server error", "err", err)
		}
	}()

	// OTLP HTTP server (:4318) — non-blocking
	httpOTLP := otlp.NewHTTPHandler(spanHandler, log)
	otlpMux := http.NewServeMux()
	otlpMux.Handle("/v1/traces", httpOTLP)
	go func() {
		log.Info("otlp http server listening", "addr", cfg.OTLP.HTTPAddr)
		if err := http.ListenAndServe(cfg.OTLP.HTTPAddr, otlpMux); err != nil {
			log.Error("otlp http server error", "err", err)
		}
	}()

	// Main REST API server (blocks until SIGINT/SIGTERM)
	handler := controller.New(nodeSvc, systemSvc, userSvc, authSvc, cfg.JWT.Secret, dispatcher, log)
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := pkghttp.NewServer(addr, handler, log)

	if err := srv.Start(); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}
