package response

import (
	"encoding/json"
	"idiom-api-services/domains/projects"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// StandardResponse represents the standard API response format.
type StandardResponse struct {
	Success    bool               `json:"success"`
	Message    string             `json:"message"`
	Data       any                `json:"data,omitempty"`
	Pagination *PaginatedResponse `json:"pagination,omitempty"`
	Meta       Meta               `json:"meta"`
}

// PaginatedResponse represents pagination information.
type PaginatedResponse struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// Meta represents request metadata.
type Meta struct {
	Timestamp string `json:"timestamp"`
}

func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func Success(w http.ResponseWriter, status int, message string, data any, pagination *PaginatedResponse) {
	resp := StandardResponse{
		Success:    true,
		Message:    message,
		Data:       data,
		Pagination: pagination,
		Meta: Meta{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
	}
	JSON(w, status, resp)
}

func Error(w http.ResponseWriter, status int, message string) {
	resp := StandardResponse{
		Success: false,
		Message: message,
		Meta: Meta{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
	}
	JSON(w, status, resp)
}

func Message(w http.ResponseWriter, status int, message string) {
	Success(w, status, message, nil, nil)
}

func OK(w http.ResponseWriter, message string, data any) {
	Success(w, http.StatusOK, message, data, nil)
}

func Created(w http.ResponseWriter, message string, data any) {
	Success(w, http.StatusCreated, message, data, nil)
}

func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func Redirect(w http.ResponseWriter, r *http.Request, redirectURLs []projects.RedirectURL, code string) bool {
	if code == "" {
		return false
	}

	redirectURL := redirectURLForUserAgent(redirectURLs, r.UserAgent())
	if redirectURL == "" {
		return false
	}

	http.Redirect(w, r, redirectURLWithCode(redirectURL, code), http.StatusSeeOther)
	return true
}

func redirectURLForUserAgent(redirectURLs []projects.RedirectURL, userAgent string) string {
	device := deviceFromUserAgent(userAgent)
	for _, redirectURL := range redirectURLs {
		if strings.EqualFold(redirectURL.Device, device) && redirectURL.URL != "" {
			return redirectURL.URL
		}
	}
	for _, redirectURL := range redirectURLs {
		if strings.EqualFold(redirectURL.Device, "web") && redirectURL.URL != "" {
			return redirectURL.URL
		}
	}
	for _, redirectURL := range redirectURLs {
		if redirectURL.URL != "" {
			return redirectURL.URL
		}
	}
	return ""
}

func deviceFromUserAgent(userAgent string) string {
	value := strings.ToLower(userAgent)
	if strings.Contains(value, "iphone") || strings.Contains(value, "ipad") || strings.Contains(value, "android") || strings.Contains(value, "mobile") {
		return "mobile"
	}
	return "web"
}

func redirectURLWithCode(redirectURL, code string) string {
	parsed, err := url.Parse(redirectURL)
	if err != nil {
		return redirectURL
	}
	query := parsed.Query()
	query.Set("code", code)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}
