package config

import (
	"idiom-api-services/packages/env"
	"os"
)

var _ = env.Load(".env")

var (
	JWTPrivateKey      = os.Getenv("JWT_PRIVATE_KEY")
	JWTPublicKey       = os.Getenv("JWT_PUBLIC_KEY")
	AuthBaseURL        = getEnv("AUTH_BASE_URL", "http://localhost:8080")
	AllowedOrigins     = getEnv("ALLOWED_ORIGINS", "http://localhost:5173,http://localhost:8081")
	VerificationSecret = os.Getenv("VERIFICATION_SECRET")
	SMTPHost           = os.Getenv("SMTP_HOST")
	SMTPPort           = os.Getenv("SMTP_PORT")
	SMTPUsername       = os.Getenv("SMTP_USERNAME")
	SMTPPassword       = os.Getenv("SMTP_PASSWORD")
	SMTPFrom           = os.Getenv("SMTP_FROM")
	PostgresDSN        = os.Getenv("POSTGRES_DSN")
	MongodbUrl         = os.Getenv("MONGODB_URL")
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
