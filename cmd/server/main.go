package main

import (
	"context"
	"flag"
	httpadapter "github.com/example/verifiable-audit-ledger/internal/adapters/http"
	pgstore "github.com/example/verifiable-audit-ledger/internal/adapters/postgres"
	"github.com/example/verifiable-audit-ledger/internal/application"
	checkpointworker "github.com/example/verifiable-audit-ledger/internal/checkpoint"
	"github.com/example/verifiable-audit-ledger/internal/config"
	ledgercrypto "github.com/example/verifiable-audit-ledger/internal/crypto"
	exportworker "github.com/example/verifiable-audit-ledger/internal/export"
	"github.com/example/verifiable-audit-ledger/internal/idempotency"
	"github.com/example/verifiable-audit-ledger/internal/observability"
	"github.com/example/verifiable-audit-ledger/internal/platform"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "configuration file")
	migrateOnly := flag.Bool("migrate-only", false, "apply migrations and exit")
	flag.Parse()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{}))
	cfg, e := config.Load(*configPath)
	if e != nil {
		log.Error("configuration failed", "error", e)
		os.Exit(1)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	store, e := pgstore.Open(ctx, cfg.DatabaseURL)
	if e != nil {
		log.Error("database failed", "error", e)
		os.Exit(1)
	}
	defer store.Close()
	if e = store.Migrate(ctx, "migrations"); e != nil {
		log.Error("migration failed", "error", e)
		os.Exit(1)
	}
	if *migrateOnly {
		return
	}
	signer, e := ledgercrypto.LoadSigner(cfg.SigningKeyFile)
	if e != nil {
		log.Error("signer failed", "error", e)
		os.Exit(1)
	}
	metrics := observability.New()
	service := application.New(store, platform.Clock{}, signer, cfg.IdempotencyTTL, cfg.CheckpointEventInterval)
	handler := httpadapter.New(service, store, log, metrics, cfg.InternalKey, cfg.RequestTimeout, cfg.MaxBodyBytes)
	public := &http.Server{Addr: cfg.PublicAddr, Handler: handler.PublicHandler(), ReadHeaderTimeout: 5 * time.Second}
	internal := &http.Server{Addr: cfg.InternalAddr, Handler: handler.InternalHandler(), ReadHeaderTimeout: 5 * time.Second}
	workerCtx, workerCancel := context.WithCancel(ctx)
	defer workerCancel()
	go exportworker.NewWorker(store, cfg.ExportDir, log).Run(workerCtx)
	go checkpointworker.NewWorker(store, service, log, cfg.CheckpointTimeInterval).Run(workerCtx)
	go idempotency.New(store, log, time.Hour).Run(workerCtx)
	errCh := make(chan error, 2)
	go func() { log.Info("public listener started", "addr", cfg.PublicAddr); errCh <- public.ListenAndServe() }()
	go func() {
		log.Info("internal listener started", "addr", cfg.InternalAddr)
		errCh <- internal.ListenAndServe()
	}()
	select {
	case <-ctx.Done():
	case e = <-errCh:
		log.Error("listener stopped", "error", e)
	}
	workerCancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = public.Shutdown(shutdownCtx)
	_ = internal.Shutdown(shutdownCtx)
	log.Info("shutdown complete")
}
