package config

import (
	"os"
)

type Config struct {
	Server         ServerConfig
	MySQL          MySQLConfig
	VictoriaMetrics VictoriaMetricsConfig
	JWT           JWTConfig
}

type ServerConfig struct {
	Port string
}

type MySQLConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

type VictoriaMetricsConfig struct {
	URL string
}

type JWTConfig struct {
	Secret string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		MySQL: MySQLConfig{
			Host:     getEnv("MYSQL_HOST", "127.0.0.1"),
			Port:     getEnv("MYSQL_PORT", "3306"),
			User:     getEnv("MYSQL_USER", "root"),
			Password: getEnv("MYSQL_PASSWORD", "rootpassword"),
			Database: getEnv("MYSQL_DATABASE", "monitor_system"),
		},
		VictoriaMetrics: VictoriaMetricsConfig{
			URL: getEnv("VICTORIAMETRICS_URL", "http://localhost:8428"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

