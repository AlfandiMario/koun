package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AlfandiMario/koun/dbsqlc"
	"github.com/AlfandiMario/koun/internal/config"
	"github.com/AlfandiMario/koun/internal/handler"
	"github.com/AlfandiMario/koun/internal/repository"
	"github.com/AlfandiMario/koun/internal/routes"
	"github.com/AlfandiMario/koun/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

//go:embed static
var staticFiles embed.FS

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("logger: %v", err)
	}
	defer logger.Sync()

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL())
	if err != nil {
		logger.Fatal("db_connect_failed", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Fatal("db_ping_failed", zap.Error(err))
	}
	logger.Info("db_connected")

	queries := dbsqlc.New(pool)

	// Repositories
	walletRepo := repository.NewWalletRepo(queries)
	txnRepo := repository.NewTxnRepo(queries)
	categoryRepo := repository.NewCategoryRepo(queries)
	assetRepo := repository.NewAssetRepo(queries)
	settingRepo := repository.NewAppSettingRepo(queries)

	// Services
	authSvc := service.NewAuthService(settingRepo, cfg.SessionSecret, logger)
	walletSvc := service.NewWalletService(walletRepo, logger)
	txnSvc := service.NewTxnService(txnRepo, pool, logger)
	categorySvc := service.NewCategoryService(categoryRepo, logger)
	assetSvc := service.NewAssetService(assetRepo, walletRepo, logger)
	dashSvc := service.NewDashboardService(walletRepo, txnRepo, logger)
	summarySvc := service.NewSummaryService(txnRepo, logger)

	// Handlers
	authH := handler.NewAuthHandler(authSvc, logger)
	dashH := handler.NewDashboardHandler(dashSvc, logger)
	walletH := handler.NewWalletHandler(walletSvc, logger)
	txnH := handler.NewTxnHandler(txnSvc, logger)
	categoryH := handler.NewCategoryHandler(categorySvc, logger)
	assetH := handler.NewAssetHandler(assetSvc, logger)
	summaryH := handler.NewSummaryHandler(summarySvc, logger)
	pageH := handler.NewPageHandler(authSvc, dashSvc, walletSvc, txnSvc, categorySvc, assetSvc, summarySvc, logger)

	// Static FS
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		logger.Fatal("static_fs_error", zap.Error(err))
	}

	// Routes
	mux := http.NewServeMux()
	routes.Setup(mux, staticFS, authSvc, pageH, authH, dashH, walletH, txnH, categoryH, assetH, summaryH)

	// Server
	addr := fmt.Sprintf(":%s", cfg.AppPort)
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("server_starting", zap.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server_error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("server_shutting_down")
	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Fatal("server_shutdown_error", zap.Error(err))
	}
	logger.Info("server_stopped")
}
