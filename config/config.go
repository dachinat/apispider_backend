package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret string
	JWTExpiry string

	FrontendBaseURL string

	Port    string
	GinMode string

	// Mock server configuration
	MockBaseDomain      string // "apispider.com" - the base domain for mock servers
	MockSubdomainPrefix string // "mock-" - slugs become subdomains like "mock-abc123.apispider.com"

	// API Doc configuration
	DocBaseDomain      string //"apispider.com" - the base domain for API docs
	DocSubdomainPrefix string // "doc-" - slugs become subdomains like "doc-abc123.apispider.com"

	// SMTP Configuration
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
	SMTPFromName string
	SMTPEnabled  bool
}

var AppConfig *Config

func LoadConfig() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, now using default environment variables")
	}

	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	smtpEnabled := getEnv("SMTP_ENABLED", "false") == "true"

	AppConfig = &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "apispider"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret: getEnv("JWT_SECRET", "some-jwt-secret"),
		JWTExpiry: getEnv("JWT_EXPIRY", "24h"),

		FrontendBaseURL: getEnv("FRONTEND_BASE_URL", "https://apispider.com"),

		Port:    getEnv("PORT", "8080"),
		GinMode: getEnv("GIN_MODE", "debug"),

		// Mock server configuration - empty means use path-based routing (/mock/:slug)
		MockBaseDomain:      getEnv("MOCK_BASE_DOMAIN", ""),
		MockSubdomainPrefix: getEnv("MOCK_SUBDOMAIN_PREFIX", ""),

		// API Doc configuration - empty means use path-based routing (/doc/:slug)
		DocBaseDomain:      getEnv("DOC_BASE_DOMAIN", ""),
		DocSubdomainPrefix: getEnv("DOC_SUBDOMAIN_PREFIX", ""),

		// SMTP Configuration
		SMTPHost:     getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:     smtpPort,
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", "noreply@apispider.com"),
		SMTPFromName: getEnv("SMTP_FROM_NAME", "APISpider"),
		SMTPEnabled:  smtpEnabled,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
