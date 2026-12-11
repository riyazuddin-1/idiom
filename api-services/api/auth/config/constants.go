package config

import "net/url"

const (
	OperationLogin             = "login"
	OperationEmailVerification = "email_verification"
	OperationPasswordReset     = "password_reset"

	TokenExpirationInSeconds = 600
	TokenIssuer              = "idiom:auth"

	VerificationPath = "/api/v1/verify"
)

var CORSAllowedOrigins = []string{
	"https://idiom-identity.onrender.com",
	"https://idiom-console.onrender.com",
	"https://notelet.vercel.app",
	"http://localhost:5173",
	"http://localhost:8080",
	"http://localhost:8081",
}

func PasswordResetPath(projectID string) string {
	return "/" + url.PathEscape(projectID) + "/password-reset"
}
