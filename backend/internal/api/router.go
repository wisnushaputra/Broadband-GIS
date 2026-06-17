package api

import (
	"net/http"

	"broadband-gis/internal/config"
	"broadband-gis/internal/handlers"
	"broadband-gis/internal/middleware"
	"broadband-gis/internal/repositories"
	"broadband-gis/internal/services"
	"broadband-gis/internal/ws"

	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config, hub *ws.Hub) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.SlogLogger())
	r.Use(gin.Recovery())

	// Initialize dependencies
	userRepo := repositories.NewUserRepository()
	oltRepo := repositories.NewOLTRepository()
	ponRepo := repositories.NewPONRepository()
	custRepo := repositories.NewCustomerRepository()
	dashboardRepo := repositories.NewDashboardRepository()
	mapRepo := repositories.NewMapRepository()
	alertRepo := repositories.NewAlertRepository()
	eventLogRepo := repositories.NewEventLogRepository()
	settingsRepo := repositories.NewSettingsRepository()

	authService := services.NewAuthService(userRepo, cfg)
	userService := services.NewUserService(userRepo)
	oltService := services.NewOLTService(oltRepo)
	ponService := services.NewPONService(ponRepo)
	custService := services.NewCustomerService(custRepo, oltRepo, ponRepo)
	dashboardService := services.NewDashboardService(dashboardRepo)
	mapService := services.NewMapService(mapRepo)
	alertService := services.NewAlertService(alertRepo)
	eventLogService := services.NewEventLogService(eventLogRepo)
	settingsService := services.NewSettingsService(settingsRepo)

	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	oltHandler := handlers.NewOLTHandler(oltService)
	ponHandler := handlers.NewPONHandler(ponService)
	custHandler := handlers.NewCustomerHandler(custService)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)
	mapHandler := handlers.NewMapHandler(mapService)
	alertHandler := handlers.NewAlertHandler(alertService)
	eventHandler := handlers.NewEventHandler(eventLogService)
	settingsHandler := handlers.NewSettingsHandler(settingsService)

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		dbStatus := "ok"
		sqlDB, err := repositories.DB.DB()
		if err != nil {
			dbStatus = "error: " + err.Error()
		} else if err := sqlDB.Ping(); err != nil {
			dbStatus = "error: " + err.Error()
		}

		healthy := dbStatus == "ok"
		statusCode := 200
		if !healthy {
			statusCode = 503
		}

		c.JSON(statusCode, gin.H{
			"success": healthy,
			"message": "Broadband GIS Monitoring System",
			"data": gin.H{
				"database": dbStatus,
				"version":  "1.0.0",
			},
		})
	})

	// API Versioning
	v1 := r.Group("/api/v1")
	{
		// Public Routes
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"success": true,
				"message": "pong",
				"data":    gin.H{},
			})
		})

		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/logout", authHandler.Logout)
		}

		// WebSocket Endpoint
		// Auth is checked via ?token= query parameter in the handler or middleware
		v1.GET("/ws", func(c *gin.Context) {
			tokenString := c.Query("token")
			if tokenString == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Missing token"})
				return
			}
			
			// Validate token
			claims, err := middleware.ValidateToken(tokenString, cfg.JWTSecret)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid token"})
				return
			}

			// Token is valid, proceed with WS upgrade
			_ = claims // can be used later if we want to store user info in the connection
			ws.ServeWS(hub, c)
		})

		// Protected Routes
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			protected.GET("/auth/me", authHandler.Me)

			// Dashboard Routes
			dashboardGroup := protected.Group("/dashboard")
			{
				dashboardGroup.GET("/summary", dashboardHandler.GetSummary)
				dashboardGroup.GET("/events", dashboardHandler.GetRecentEvents)
			}

			// Map Routes
			mapGroup := protected.Group("/map")
			{
				mapGroup.GET("/customers", mapHandler.GetCustomers)
				mapGroup.GET("/customer/:customer_id", mapHandler.GetCustomerDetail)
			}

			// OLT Routes
			oltsGroup := protected.Group("/olts")
			{
				oltsGroup.GET("", oltHandler.ListOLTs)
				oltsGroup.GET("/stats", oltHandler.GetAllStats)
				oltsGroup.GET("/:id/stats", oltHandler.GetStats)
				oltsGroup.POST("", oltHandler.CreateOLT)
				oltsGroup.PUT("/:id", oltHandler.UpdateOLT)
				oltsGroup.DELETE("/:id", oltHandler.DeleteOLT)
				oltsGroup.POST("/:id/test", oltHandler.TestConnection)
			}

			// PON Routes
			ponsGroup := protected.Group("/pons")
			{
				ponsGroup.GET("", ponHandler.GetAllStats)
				ponsGroup.GET("/:id", ponHandler.GetStats)
			}

			// Alert Routes
			alertsGroup := protected.Group("/alerts")
			{
				alertsGroup.GET("", alertHandler.GetAllAlerts)
				alertsGroup.GET("/active", alertHandler.GetActiveAlerts)
				alertsGroup.GET("/:id", alertHandler.GetAlertByID)
			}

			// Event Routes
			eventsGroup := protected.Group("/events")
			{
				eventsGroup.GET("", eventHandler.ListEvents)
				eventsGroup.GET("/:id", eventHandler.GetEventDetail)
			}

			// Settings Routes
			settingsGroup := protected.Group("/settings")
			{
				settingsGroup.GET("", settingsHandler.GetSettings)
				settingsGroup.PUT("", settingsHandler.UpdateSettings)
			}

			// Customer Routes
			customersGroup := protected.Group("/customers")
			{
				customersGroup.GET("", custHandler.ListCustomers)
				customersGroup.POST("", custHandler.CreateCustomer)
				customersGroup.GET("/:id", custHandler.GetCustomer)
				customersGroup.PUT("/:id", custHandler.UpdateCustomer)
				customersGroup.DELETE("/:id", custHandler.DeleteCustomer)
				customersGroup.POST("/import", custHandler.ImportCSV)
			}

			// Admin only routes
			adminOnly := protected.Group("/")
			adminOnly.Use(middleware.RoleMiddleware("admin"))
			{
				adminOnly.POST("/users", userHandler.CreateUser)
			}
		}
	}

	return r
}
