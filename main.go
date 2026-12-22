package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/lc-Master/impresion-etiquetas/internal/config"
	"github.com/lc-Master/impresion-etiquetas/internal/logger"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/database"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/erp"
	apphttp "github.com/lc-Master/impresion-etiquetas/internal/platform/http"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/http/handlers"
	"github.com/lc-Master/impresion-etiquetas/internal/platform/http/routes"
	"github.com/lc-Master/impresion-etiquetas/internal/repository"
	"github.com/lc-Master/impresion-etiquetas/internal/services"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load config", "error", err)
	}
	logger.Init(cfg.LogConfig)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.NewSQLServerConnection(ctx, &cfg.SQLServerConfig)
	if err != nil {
		slog.Error("failed to initialize database connection", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("failed to close database connection", "error", err)
		} else {
			slog.Info("database connection closed")
		}
	}()

	if err := database.RunMigrations(ctx, db, &cfg.SQLServerConfig); err != nil {
		slog.Error("failed to run database migrations", "error", err)
		os.Exit(1)
	}

	rmhDB, err := database.NewSQLServerRMHConnection(ctx, &cfg.SQLServerRMHConfig)
	if err != nil {
		slog.Error("failed to initialize RMH database connection", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := rmhDB.Close(); err != nil {
			slog.Error("failed to close RMH database connection", "error", err)
		} else {
			slog.Info("RMH database connection closed")
		}
	}()

	client := erp.NewClient()

	productService := services.NewProductService(client, cfg.ConsultanAPIURL, cfg.WebAPIURL)

	userRepo := repository.NewUserRepository(db)
	floorRepo := repository.NewFloorRepository(db)
	printRepo := repository.NewPrintRepository(db)
	rmhRepo := repository.NewRMHRepository(rmhDB)
	printedRepo := repository.NewPrintedItemRepository(db)

	erpLiveService := services.NewERPLiveService(client, cfg.ConsultanAPIURL, cfg.WebAPIURL, rmhRepo)
	zplBuilder := services.NewZPLBuilder()
	authService := services.NewAuthService(userRepo, cfg.JwtConfig)
	userService := services.NewUserService(userRepo)
	floorService := services.NewFloorService(floorRepo, erpLiveService)
	auditService := services.NewRMHAuditService(rmhRepo, printedRepo, erpLiveService)
	printService := services.NewPrintService(printRepo, floorRepo, erpLiveService, zplBuilder, auditService)

	dailyAuditCron := services.NewDailyAuditCron(auditService)
	dailyAuditCron.Start(ctx)

	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	floorHandler := handlers.NewFloorHandler(floorService)
	printHandler := handlers.NewPrintHandler(printService)
	auditHandler := handlers.NewAuditHandler(auditService)

	srv := apphttp.NewServer(cfg.Port, cfg.AppCORS, productService)
	routes.RegisterInternalRoutes(srv.Echo(), authService, authHandler, userHandler, floorHandler, printHandler, auditHandler)
	if err := srv.Start(ctx); err != nil {
		slog.Error("server stopped with error", "error", err)
		os.Exit(1)
	}

	slog.Info("server shutdown completed")
}
