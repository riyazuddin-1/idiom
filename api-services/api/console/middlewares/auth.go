package middlewares

import (
	"errors"
	"net/http"

	authmiddlewares "idiom-api-services/api/auth/middlewares"
	"idiom-api-services/api/console/config"
	"idiom-api-services/domains/organizations"
	"idiom-api-services/packages/middleware"
	"idiom-api-services/packages/request"
	response "idiom-api-services/packages/response"
)

func roleRank(role string) int {
	switch role {
	case "owner":
		return 3
	case "admin":
		return 2
	case "member":
		return 1
	default:
		return 0
	}
}

func AuthorizeOrg(minRole string) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
			if !ok || user == nil {
				response.Error(w, http.StatusUnauthorized, "Unauthorized")
				return
			}

			oid := r.PathValue("oid")
			if oid == "" {
				response.Error(w, http.StatusBadRequest, "Organization ID is required")
				return
			}

			member, err := config.Members.GetMember(r.Context(), oid, user.IdentityID)
			if err != nil {
				if errors.Is(err, organizations.ErrMemberNotFound) {
					response.Error(w, http.StatusForbidden, "Forbidden")
					return
				}
				response.Error(w, http.StatusInternalServerError, "Failed to verify organization access")
				return
			}

			if member.Status != "active" || roleRank(member.Role) < roleRank(minRole) {
				response.Error(w, http.StatusForbidden, "Forbidden")
				return
			}

			r = request.Set(r, "org_member", member)
			next.ServeHTTP(w, r)
		})
	}
}
