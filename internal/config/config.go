package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type LogConfig struct {
	FileName   string
	MaxSizeMB  int
	MaxBackups int
	MaxAge     int
	Compress   bool
}

type SQLServerRMHConfig struct {
	Host                   string
	Port                   int
	User                   string
	Password               string
	Database               string
	Encrypt                bool
	TrustServerCertificate bool
	ConnectionTimeout      int
	ReconnectionAttempts   int
}

type SQLServerConfig struct {
	Host                   string
	Port                   int
	User                   string
	Password               string
	Database               string
	Encrypt                bool
	TrustServerCertificate bool
	ConnectionTimeout      int
	ReconnectionAttempts   int
	RunMigration           bool
}

type JwtConfig struct {
	Secret              string
	AccessExpiryMinutes int
	RefreshExpiryDays   int
}

type Config struct {
	AppName            string
	AppCORS            string
	Port               string
	ConsultanAPIURL    url.URL
	WebAPIURL          url.URL
	LogConfig          LogConfig
	SQLServerConfig    SQLServerConfig
	SQLServerRMHConfig SQLServerRMHConfig
	JwtConfig          JwtConfig
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	cfg := &Config{
		AppName:         getEnv("APP_NAME", "Impresion Etiquetas"),
		AppCORS:         getEnv("APP_CORS", "http://localhost:5173"),
		Port:            getEnv("PORT", "8000"),
		ConsultanAPIURL: getEnv("CONSULTAN_API_URL", url.URL{}),
		WebAPIURL:       getEnv("WEB_API_URL", url.URL{}),
		LogConfig: LogConfig{
			FileName:   getEnv("LOG_FILE_NAME", "logs/app.log"),
			MaxSizeMB:  getEnv("LOG_MAX_SIZE_MB", 10),
			MaxBackups: getEnv("LOG_MAX_BACKUPS", 3),
			MaxAge:     getEnv("LOG_MAX_AGE", 7),
			Compress:   getEnv("LOG_COMPRESS", true),
		},
		SQLServerConfig: SQLServerConfig{
			Host:                   getEnv("SQLSERVER_HOST", "localhost"),
			Port:                   getEnv("SQLSERVER_PORT", 1433),
			User:                   getEnv("SQLSERVER_USER", "sa"),
			Password:               getEnv("SQLSERVER_PASSWORD", ""),
			Database:               getEnv("SQLSERVER_DATABASE", ""),
			Encrypt:                getEnv("SQLSERVER_ENCRYPT", true),
			TrustServerCertificate: getEnv("SQLSERVER_TRUST_SERVER_CERTIFICATE", true),
			ConnectionTimeout:      getEnv("SQLSERVER_CONNECTION_TIMEOUT", 30),
			ReconnectionAttempts:   getEnv("SQLSERVER_RECONNECTION_ATTEMPTS", 5),
			RunMigration:           getEnv("RUN_MIGRATIONS", true),
		},
		SQLServerRMHConfig: SQLServerRMHConfig{
			Host:                   getEnv("SQLSERVER_RMH_HOST", "localhost"),
			Port:                   getEnv("SQLSERVER_RMH_PORT", 1433),
			User:                   getEnv("SQLSERVER_RMH_USER", "sa"),
			Password:               getEnv("SQLSERVER_RMH_PASSWORD", ""),
			Database:               getEnv("SQLSERVER_RMH_DATABASE", ""),
			Encrypt:                getEnv("SQLSERVER_RMH_ENCRYPT", true),
			TrustServerCertificate: getEnv("SQLSERVER_RMH_TRUST_SERVER_CERTIFICATE", true),
			ConnectionTimeout:      getEnv("SQLSERVER_RMH_CONNECTION_TIMEOUT", 30),
			ReconnectionAttempts:   getEnv("SQLSERVER_RMH_RECONNECTION_ATTEMPTS", 5),
		},
		JwtConfig: JwtConfig{
			Secret:              getEnv("JWT_SECRET", ""),
			AccessExpiryMinutes: getEnv("JWT_ACCESS_EXPIRY_MINUTES", 5),
			RefreshExpiryDays:   getEnv("JWT_REFRESH_EXPIRY_DAYS", 7),
		},
	}

	var missing []string
	if strings.TrimSpace(cfg.SQLServerConfig.Password) == "" {
		missing = append(missing, "SQLSERVER_PASSWORD")
	}
	if strings.TrimSpace(cfg.SQLServerConfig.Database) == "" {
		missing = append(missing, "SQLSERVER_DATABASE")
	}
	if strings.TrimSpace(cfg.SQLServerRMHConfig.Password) == "" {
		missing = append(missing, "SQLSERVER_RMH_PASSWORD")
	}
	if strings.TrimSpace(cfg.SQLServerRMHConfig.Database) == "" {
		missing = append(missing, "SQLSERVER_RMH_DATABASE")
	}
	if strings.TrimSpace(cfg.JwtConfig.Secret) == "" {
		missing = append(missing, "JWT_SECRET")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	return cfg, nil
}

func getEnv[T string | int | bool | url.URL](key string, defaultValue T) T {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	switch any(defaultValue).(type) {
	case string:
		return any(value).(T)
	case int:
		i, err := strconv.Atoi(value)
		if err != nil {
			return defaultValue
		}
		return any(i).(T)
	case bool:
		b, err := strconv.ParseBool(value)
		if err != nil {
			return defaultValue
		}
		return any(b).(T)
	case url.URL:
		u, err := url.Parse(value)
		if err != nil {
			return defaultValue
		}
		return any(*u).(T)
	default:
		return defaultValue
	}
}
