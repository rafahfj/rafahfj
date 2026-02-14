package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Google   GoogleConfig
	RTDN     RTDNConfig
	RateLimit RateLimitConfig
}

type ServerConfig struct {
	Port string
	Env  string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string
}

type JWTConfig struct {
	PrivateKeyPath  string
	PublicKeyPath   string
	AccessExpiry    time.Duration
	RefreshExpiry   time.Duration
}

type GoogleConfig struct {
	CredentialsPath string
	PackageName     string
}

type RTDNConfig struct {
	ProjectID    string
	Subscription string
}

type RateLimitConfig struct {
	Public         int
	Authenticated  int
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found, using environment variables")
	}

	accessExpiry, _ := time.ParseDuration(getEnv("JWT_ACCESS_EXPIRY", "15m"))
	refreshExpiry, _ := time.ParseDuration(getEnv("JWT_REFRESH_EXPIRY", "720h"))

	return &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
			Env:  getEnv("ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			Name:     getEnv("DB_NAME", "laundryku"),
			User:     getEnv("DB_USER", "laundryku_app"),
			Password: getEnv("DB_PASSWORD", ""),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
		JWT: JWTConfig{
			PrivateKeyPath: getEnv("JWT_PRIVATE_KEY_PATH", "./secrets/jwt_private.pem"),
			PublicKeyPath:  getEnv("JWT_PUBLIC_KEY_PATH", "./secrets/jwt_public.pem"),
			AccessExpiry:   accessExpiry,
			RefreshExpiry:  refreshExpiry,
		},
		Google: GoogleConfig{
			CredentialsPath: getEnv("GOOGLE_APPLICATION_CREDENTIALS", "./secrets/service-account.json"),
			PackageName:     getEnv("GOOGLE_PLAY_PACKAGE_NAME", "com.laundryku.app"),
		},
		RTDN: RTDNConfig{
			ProjectID:    getEnv("RTDN_PUBSUB_PROJECT", "laundryku-app"),
			Subscription: getEnv("RTDN_PUBSUB_SUBSCRIPTION", "rtdn-push"),
		},
		RateLimit: RateLimitConfig{
			Public:        getEnvInt("RATE_LIMIT_PUBLIC", 20),
			Authenticated: getEnvInt("RATE_LIMIT_AUTHENTICATED", 100),
		},
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intVal int
		fmt.Sscanf(value, "%d", &intVal)
		return intVal
	}
	return defaultValue
}

func (c *Config) GetDatabaseDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}
