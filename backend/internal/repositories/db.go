package repositories

import (
	"log/slog"
	"os"
	"path/filepath"

	"broadband-gis/internal/models"

	"broadband-gis/internal/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB(dbPath string) {
	// Ensure directory exists for SQLite db file
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		slog.Error("failed to create database directory", "error", err)
		panic("failed to create database directory")
	}

	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: utils.NewSlogGormLogger(logger.Info),
	})

	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		panic("failed to connect to database")
	}

	slog.Info("Successfully connected to SQLite database")
	
	// AutoMigrate all models
	err = DB.AutoMigrate(
		&models.User{},
		&models.OLTDevice{},
		&models.PONPort{},
		&models.Customer{},
		&models.ONURealtime{},
		&models.EventLog{},
		&models.MassOutageAlert{},
		&models.ImportHistory{},
		&models.SystemSetting{},
	)
	if err != nil {
		slog.Error("failed to auto migrate database", "error", err)
		panic("failed to auto migrate database")
	}
	slog.Info("Database schema migrated successfully")
	
	seedAdminUser()
}

func seedAdminUser() {
	var count int64
	if err := DB.Model(&models.User{}).Count(&count).Error; err != nil {
		slog.Error("failed to count users for seeding", "error", err)
		return
	}

	if count == 0 {
		slog.Info("No users found. Seeding default admin user.")
		
		hashed, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		
		admin := models.User{
			Name:         "Administrator",
			Email:        "admin@broadband-gis.local",
			Username:     "admin",
			PasswordHash: string(hashed),
			Role:         "admin",
			IsActive:     true,
		}
		
		if err := DB.Create(&admin).Error; err != nil {
			slog.Error("Failed to seed admin user", "error", err)
		} else {
			slog.Info("Admin user seeded successfully. Username: admin, Password: admin123")
		}
	}
}
