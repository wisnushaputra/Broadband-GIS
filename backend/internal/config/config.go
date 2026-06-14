package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv         string
	AppPort        string
	APIVersion     string
	DBDriver       string
	DBPath         string
	JWTSecret      string
	JWTExpiration  string
	PollingInterval int
	PollingWorkers  int
	SSHTimeout      int
	SSHRetries      int
	OutageThreshold int
}

func LoadConfig() *Config {
	// Try loading .env from different relative paths just in case
	err := godotenv.Load(".env")
	if err != nil {
		_ = godotenv.Load("../../.env")
	}

	return &Config{
		AppEnv:          getEnv("APP_ENV", "development"),
		AppPort:         getEnv("APP_PORT", "8080"),
		APIVersion:      getEnv("API_VERSION", "v1"),
		DBDriver:        getEnv("DB_DRIVER", "sqlite"),
		DBPath:          getEnv("DB_PATH", "data/broadband_gis.db"),
		JWTSecret:       getEnv("JWT_SECRET", "secret"),
		JWTExpiration:   getEnv("JWT_EXPIRATION", "24h"),
		PollingInterval: getEnvAsInt("POLLING_INTERVAL", 60),
		PollingWorkers:  getEnvAsInt("POLLING_WORKERS", 10),
		SSHTimeout:      getEnvAsInt("SSH_TIMEOUT", 10),
		SSHRetries:      getEnvAsInt("SSH_RETRIES", 3),
		OutageThreshold: getEnvAsInt("OUTAGE_THRESHOLD_PERCENT", 30),
	}
}

func getEnv(key string, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt(name string, defaultVal int) int {
	valueStr := getEnv(name, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultVal
}
