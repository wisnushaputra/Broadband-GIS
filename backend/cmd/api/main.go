package main

import (
	"fmt"
	"log/slog"

	"broadband-gis/internal/api"
	"broadband-gis/internal/config"
	"broadband-gis/internal/repositories"
	"broadband-gis/internal/scheduler"
	"broadband-gis/internal/services"
	"broadband-gis/internal/ssh"
	"broadband-gis/internal/utils"
	"broadband-gis/internal/ws"
)

func main() {
	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Initialize Logger
	utils.InitLogger(cfg.AppEnv)
	slog.Info("Starting Broadband GIS Monitoring System")

	// 3. Initialize Database
	repositories.InitDB(cfg.DBPath)

	// 4. Initialize SSH Polling Engine
	oltRepo := repositories.NewOLTRepository()
	ponRepo := repositories.NewPONRepository()
	onuRepo := repositories.NewONURealtimeRepository()
	eventRepo := repositories.NewEventLogRepository()

	alertRepo := repositories.NewAlertRepository()
	settingsRepo := repositories.NewSettingsRepository()
	settingsService := services.NewSettingsService(settingsRepo)
	customerRepo := repositories.NewCustomerRepository()

	sshPool := ssh.NewSSHPool()
	executor := ssh.NewCommandExecutor(sshPool)
	worker := ssh.NewPollingWorker(executor, oltRepo, ponRepo, customerRepo)

	pollingScheduler := scheduler.NewPollingScheduler(worker, oltRepo, onuRepo, eventRepo, ponRepo, alertRepo, settingsService, customerRepo)
	pollingScheduler.Start()
	slog.Info("Polling scheduler started")

	// 5. Initialize WebSocket Hub
	hub := ws.InitHub()
	go hub.Run()

	// 6. Setup Router
	r := api.SetupRouter(cfg, hub)

	// 6. Start Server
	addr := fmt.Sprintf(":%s", cfg.AppPort)
	slog.Info("Server listening", "port", cfg.AppPort)
	if err := r.Run(addr); err != nil {
		slog.Error("Failed to start server", "error", err)
		pollingScheduler.Stop()
		sshPool.CloseAll()
	}
}

