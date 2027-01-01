package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"go.uber.org/fx"
)

type EnvSnapshot struct {
	IsProd                   bool
	AccessControlAllowOrigin string
}

type Config struct {
	AppEnv                   string
	IsProd                   bool
	AppPort                  string
	AccessControlAllowOrigin string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	AuthGRPCAddr  string
	ImageGRPCAddr string
	GRPCTimeout   time.Duration

	RefreshCookieName   string
	RefreshCookieDomain string
	RefreshCookiePath   string
	RefreshCookieSecure bool
	RefreshCookieSameSite string
	RefreshCookieMaxAge int

	AuthRateLimitRPM int
	PayloadCryptoEnabled bool
}

func NewConfig() *Config {
	_ = godotenv.Load("../../env/api-app.env")

	payloadCryptoEnabled, _ := strconv.ParseBool(getEnv("PAYLOAD_CRYPTO_ENABLED", "false"))

	isProd, _ := strconv.ParseBool(getEnv("IS_PROD", "false"))
	timeoutSec, err := strconv.Atoi(getEnv("GRPC_TIMEOUT_SECONDS", "15"))
	if err != nil || timeoutSec <= 0 {
		timeoutSec = 15
	}

	cookieSecure, err := strconv.ParseBool(getEnv("COOKIE_SECURE", strconv.FormatBool(isProd)))
	if err != nil {
		cookieSecure = isProd
	}

	cookieMaxAge, err := strconv.Atoi(getEnv("REFRESH_COOKIE_MAX_AGE_SECONDS", strconv.Itoa(7*24*3600)))
	if err != nil || cookieMaxAge <= 0 {
		cookieMaxAge = 7 * 24 * 3600
	}

	authRateLimitRPM, err := strconv.Atoi(getEnv("AUTH_RATE_LIMIT_RPM", "10"))
	if err != nil || authRateLimitRPM <= 0 {
		authRateLimitRPM = 10
	}

	return &Config{
		AppEnv:                   getEnv("APP_ENV", "development"),
		IsProd:                   isProd,
		AppPort:                  getEnv("APP_PORT", "8080"),
		AccessControlAllowOrigin: getEnv("ACCESS_CONTROL_ALLOW_ORIGIN", "http://localhost:4200"),

		DBHost:     getEnv("DB_HOST", "raqimetry-postgres"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "raqimetry"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		AuthGRPCAddr:  getEnv("AUTH_GRPC_ADDR", "raqimetry-auth:50051"),
		ImageGRPCAddr: getEnv("IMAGE_GRPC_ADDR", "raqimetry-image:50052"),
		GRPCTimeout:   time.Duration(timeoutSec) * time.Second,

		RefreshCookieName:     getEnv("REFRESH_COOKIE_NAME", "raqimetry_refresh_token"),
		RefreshCookieDomain:   getEnv("COOKIE_DOMAIN", ""),
		RefreshCookiePath:     getEnv("COOKIE_PATH", "/raqimetry-app/v1/auth"),
		RefreshCookieSecure:   cookieSecure,
		RefreshCookieSameSite: getEnv("COOKIE_SAMESITE", "Lax"),
		RefreshCookieMaxAge:   cookieMaxAge,
		
		AuthRateLimitRPM: authRateLimitRPM,
		PayloadCryptoEnabled: payloadCryptoEnabled,
	}
}

func (c *Config) Snapshot() EnvSnapshot {
	return EnvSnapshot{
		IsProd:                   c.IsProd,
		AccessControlAllowOrigin: c.AccessControlAllowOrigin,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

var Module = fx.Module("config", fx.Provide(NewConfig))