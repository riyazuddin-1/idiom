package middlewares

import (
	"idiom-api-services/domains/projects"
	"idiom-api-services/packages/jwt"
	"idiom-api-services/packages/middleware"
	"idiom-api-services/packages/request"
	response "idiom-api-services/packages/response"
	"log"
	"net/http"
	"strings"
)

type AuthUser struct {
	IdentityID string
	SessionID  string
	ProjectID  string
}

func VerifyProject(projectService *projects.Service) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			projectIdentifier := r.PathValue("project_id")
			if projectIdentifier == "" {
				log.Printf("project verification failed: missing project path param path=%q", r.URL.Path)
				http.NotFound(w, r)
				return
			}

			project, active, err := projectService.ResolveActive(r.Context(), projectIdentifier)
			if err != nil {
				log.Printf("project verification errored project=%q path=%q: %v", projectIdentifier, r.URL.Path, err)
				response.Error(w, http.StatusInternalServerError, "Failed to resolve project")
				return
			}
			if !active {
				log.Printf("project verification failed project=%q path=%q", projectIdentifier, r.URL.Path)
				http.NotFound(w, r)
				return
			}

			r = request.Set(r, "project", project)
			next.ServeHTTP(w, r)
		})
	}
}

func VerifyUserToken(jwtSettings *jwt.JWTSettings, r *http.Request) (*http.Request, bool) {
	authorization := r.Header.Get("Authorization")
	if !strings.HasPrefix(authorization, "Bearer ") {
		return r, false
	}

	token := strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer "))
	if token == "" {
		return r, false
	}

	claims, err := jwtSettings.VerifyToken(token)
	if err != nil {
		return r, false
	}

	identityID := claims.String("sub")
	sessionID := claims.String("sid")
	projectID := claims.String("pid")
	if identityID == "" || sessionID == "" || projectID == "" {
		return r, false
	}

	if routeProject, ok := request.Get(r, "project").(*projects.Project); ok && routeProject != nil && routeProject.ID != projectID {
		return r, false
	}

	user := &AuthUser{
		IdentityID: identityID,
		SessionID:  sessionID,
		ProjectID:  projectID,
	}

	return request.Set(r, "user", user), true
}

func Authenticate(jwtSettings *jwt.JWTSettings) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r, ok := VerifyUserToken(jwtSettings, r)
			if !ok {
				response.Error(w, http.StatusUnauthorized, "Unauthorized")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
