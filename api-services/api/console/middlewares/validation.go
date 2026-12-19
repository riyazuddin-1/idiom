package middlewares

import (
	"net/http"
	"strings"

	"idiom-api-services/domains/organizations"
	"idiom-api-services/domains/projects"
	"idiom-api-services/packages/middleware"
	"idiom-api-services/packages/request"
	"idiom-api-services/packages/response"
)

type StatusPayload struct {
	Status string `json:"status"`
}

func ValidateCreateOrganization() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			res := request.Body[organizations.CreateInput](r)
			if res.Err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			if strings.TrimSpace(res.Data.Name) == "" {
				response.Error(w, http.StatusBadRequest, "Organization name is required")
				return
			}
			r = request.Set(r, "payload", &res.Data)
			next.ServeHTTP(w, r)
		})
	}
}

func ValidateUpdateOrganization() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			res := request.Body[organizations.UpdateInput](r)
			if res.Err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			if strings.TrimSpace(res.Data.Name) == "" {
				response.Error(w, http.StatusBadRequest, "Organization name is required")
				return
			}
			r = request.Set(r, "payload", &res.Data)
			next.ServeHTTP(w, r)
		})
	}
}

func ValidateStatus() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			res := request.Body[StatusPayload](r)
			if res.Err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			r = request.Set(r, "payload", &res.Data)
			next.ServeHTTP(w, r)
		})
	}
}

func ValidateCreateProject() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			res := request.Body[projects.CreateInput](r)
			if res.Err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			if strings.TrimSpace(res.Data.Name) == "" {
				response.Error(w, http.StatusBadRequest, "Project name is required")
				return
			}
			r = request.Set(r, "payload", &res.Data)
			next.ServeHTTP(w, r)
		})
	}
}

func ValidateUpdateProject() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			res := request.Body[projects.UpdateInput](r)
			if res.Err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			if strings.TrimSpace(res.Data.Name) == "" {
				response.Error(w, http.StatusBadRequest, "Project name is required")
				return
			}
			r = request.Set(r, "payload", &res.Data)
			next.ServeHTTP(w, r)
		})
	}
}

func ValidateInviteMember() middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			res := request.Body[organizations.InviteMemberInput](r)
			if res.Err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			if strings.TrimSpace(res.Data.Email) == "" {
				response.Error(w, http.StatusBadRequest, "Email is required")
				return
			}
			r = request.Set(r, "payload", &res.Data)
			next.ServeHTTP(w, r)
		})
	}
}
