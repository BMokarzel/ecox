package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"ecox/config"
	"ecox/internal/controller"
	"ecox/internal/job"
	"ecox/internal/repository"
	"ecox/internal/service"
	pkghttp "ecox/pkg/http"
	"ecox/pkg/logger"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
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

	driver, err := neo4j.NewDriverWithContext(
		cfg.Neo4j.URI,
		neo4j.BasicAuth(cfg.Neo4j.User, cfg.Neo4j.Password, ""),
	)
	if err != nil {
		log.Error("failed to create neo4j driver", "err", err)
		os.Exit(1)
	}
	defer driver.Close(nil)

	nodeRepo := &repository.NodeRepository{Driver: driver, Log: log}
	systemRepo := &repository.SystemRepository{Driver: driver, Log: log}

	nodeSvc := service.NewNodeService(nodeRepo, log)
	systemSvc := service.NewSystemService(systemRepo, log)

	dispatcher := job.NewChannelDispatcher(100, log)
	dispatcher.Start(context.Background())

	handler := controller.New(nodeSvc, systemSvc, dispatcher, log)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := pkghttp.NewServer(addr, handler, log)

	if err := srv.Start(); err != nil {
		log.Error("server error", "err", err)
		os.Exit(1)
	}
}
