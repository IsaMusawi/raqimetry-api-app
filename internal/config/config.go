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
}

func NewConfig() *Config {
	_ = godotenv.Load("../../env/api-app.env")

	isProd, _ := strconv.ParseBool(getEnv("IS_PROD", "false"))
	timeoutSec, err := strconv.Atoi(getEnv("GRPC_TIMEOUT_SECONDS", "15"))
	if err != nil || timeoutSec <= 0 {
		timeoutSec = 15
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