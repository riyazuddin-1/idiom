package middlewares

import (
	"errors"
	"idiom-api-services/packages/middleware"
	"idiom-api-services/packages/request"
	response "idiom-api-services/packages/response"
	"net/http"
	"net/mail"
	"strings"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url"`
}

type PasswordResetEmailRequest struct {
	Email string
}

type PasswordResetRequest struct {
	Scope           string `json:"scope"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

type TokenRequest struct {
	Code      string `json:"code"`
	ProjectID string `json:"project_id"`
	APIKey    string `json:"api_key"`
}

func ValidateLoginRequest() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req LoginRequest

			if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
				res := request.Body[LoginRequest](r)
				if res.Err != nil {
					response.Error(w, http.StatusBadRequest, "Invalid request payload")
					return
				}
				req = res.Data
			} else {
				if err := r.ParseForm(); err != nil {
					response.Error(w, http.StatusBadRequest, "Invalid request payload")
					return
				}
				req.Email = r.FormValue("email")
				req.Password = r.FormValue("password")
			}

			if req.Email == "" || req.Password == "" {
				response.Error(w, http.StatusBadRequest, "Email and password are required")
				return
			}

			email, err := normalizeEmail(req.Email)
			if err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid email address")
				return
			}
			req.Email = email

			r = request.Set(r, "payload", &req)
			next.ServeHTTP(w, r)
		})
	}
}

func ValidateRegisterRequest() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req RegisterRequest

			if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
				res := request.Body[RegisterRequest](r)
				if res.Err != nil {
					response.Error(w, http.StatusBadRequest, "Invalid request payload")
					return
				}
				req = res.Data
			} else {
				if err := r.ParseForm(); err != nil {
					response.Error(w, http.StatusBadRequest, "Invalid request payload")
					return
				}
				req.Email = r.FormValue("email")
				req.Password = r.FormValue("password")
				req.FirstName = r.FormValue("first_name")
				req.LastName = r.FormValue("last_name")
				req.DisplayName = r.FormValue("display_name")
				req.AvatarURL = r.FormValue("avatar_url")
			}

			if req.Email == "" || req.Password == "" {
				response.Error(w, http.StatusBadRequest, "Email and password are required")
				return
			}

			email, err := normalizeEmail(req.Email)
			if err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid email address")
				return
			}
			req.Email = email

			r = request.Set(r, "payload", &req)
			next.ServeHTTP(w, r)
		})
	}
}

func ValidatePasswordResetEmailRequest() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			email, err := normalizeEmail(request.Query(r, "email"))
			if err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid email address")
				return
			}

			r = request.Set(r, "payload", &PasswordResetEmailRequest{
				Email: email,
			})
			next.ServeHTTP(w, r)
		})
	}
}

func ValidatePasswordResetRequest() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req PasswordResetRequest

			if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
				res := request.Body[PasswordResetRequest](r)
				if res.Err != nil {
					response.Error(w, http.StatusBadRequest, "Invalid request payload")
					return
				}
				req = res.Data
			} else {
				if err := r.ParseForm(); err != nil {
					response.Error(w, http.StatusBadRequest, "Invalid request payload")
					return
				}
				req.Scope = r.FormValue("scope")
				req.Password = r.FormValue("password")
				req.ConfirmPassword = r.FormValue("confirm_password")
			}

			if req.Scope == "" || req.Password == "" || req.ConfirmPassword == "" {
				response.Error(w, http.StatusBadRequest, "Scope, password, and confirm password are required")
				return
			}

			if req.Password != req.ConfirmPassword {
				response.Error(w, http.StatusBadRequest, "Passwords do not match")
				return
			}

			r = request.Set(r, "payload", &req)
			next.ServeHTTP(w, r)
		})
	}
}

func ValidateTokenRequest() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req TokenRequest

			if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
				res := request.Body[TokenRequest](r)
				if res.Err != nil {
					response.Error(w, http.StatusBadRequest, "Invalid request payload")
					return
				}
				req = res.Data
			} else {
				if err := r.ParseForm(); err != nil {
					response.Error(w, http.StatusBadRequest, "Invalid request payload")
					return
				}
				req.Code = r.FormValue("code")
				req.APIKey = r.FormValue("api_key")
			}

			req.Code = strings.TrimSpace(req.Code)
			req.ProjectID = strings.TrimSpace(r.Header.Get("X-Project-ID"))
			req.APIKey = strings.TrimSpace(req.APIKey)

			if req.Code == "" || req.ProjectID == "" {
				response.Error(w, http.StatusBadRequest, "Code and project_id are required")
				return
			}

			r = request.Set(r, "payload", &req)
			next.ServeHTTP(w, r)
		})
	}
}

func normalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(email)

	address, err := mail.ParseAddress(normalized)
	if err != nil {
		return "", err
	}

	if address.Name != "" || address.Address != normalized {
		return "", errors.New("invalid_email")
	}

	return normalized, nil
}

type UpdateProfileRequest struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	DisplayName string `json:"display_name"`
}

func ValidateUpdateProfile() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			res := request.Body[UpdateProfileRequest](r)
			if res.Err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid request payload")
				return
			}

			req := res.Data
			req.FirstName = strings.TrimSpace(req.FirstName)
			req.LastName = strings.TrimSpace(req.LastName)
			req.DisplayName = strings.TrimSpace(req.DisplayName)

			if req.FirstName == "" && req.LastName == "" && req.DisplayName == "" {
				response.Error(w, http.StatusBadRequest, "At least one profile field is required")
				return
			}

			r = request.Set(r, "payload", &req)
			next.ServeHTTP(w, r)
		})
	}
}
