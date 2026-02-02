package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Eferigho/go-scheduler/internal/config"
	"github.com/Eferigho/go-scheduler/internal/grpcserver"
	"github.com/Eferigho/go-scheduler/internal/repository/postgres"
	"github.com/Eferigho/go-scheduler/internal/service"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfgPath := "configs/config.yaml"
	if p := os.Getenv("CONFIG_PATH"); p != "" {
		cfgPath = p
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	level := slog.LevelInfo
	if cfg.Logging.Level == "debug" {
		level = slog.LevelDebug
	} else if cfg.Logging.Level == "warn" || cfg.Logging.Level == "warning" {
		level = slog.LevelWarn
	} else if cfg.Logging.Level == "error" {
		level = slog.LevelError
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})))

	ctx := context.Background()

	// Run migrations
	m, err := migrate.New("file://migrations", cfg.Database.URL)
	if err != nil {
		slog.Error("create migrate", "error", err)
		os.Exit(1)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		slog.Error("migrate up", "error", err)
		os.Exit(1)
	}
	if err == nil {
		slog.Info("migrations applied")
	}
	m.Close()

	db, err := postgres.New(ctx, cfg.Database.URL, int32(cfg.Database.MaxOpenConns), int32(cfg.Database.MaxIdleConns))
	if err != nil {
		slog.Error("connect database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	svc := service.NewAppointmentService(db)
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	grpcWebAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.GRPCWebPort)
	srv := grpcserver.New(svc, addr)
	srv.SetGRPCWebAddr(grpcWebAddr)

	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.Serve(ctx); err != nil && err != context.Canceled {
			slog.Error("server error", "error", err)
		}
	}()

	slog.Info("Scheduler gRPC server listening", "addr", addr, "grpc_web_addr", grpcWebAddr)
	<-ctx.Done()
	slog.Info("Shutting down...")
}
