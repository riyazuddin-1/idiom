package routes

import (
	"net/http"

	authmiddlewares "idiom-api-services/api/auth/middlewares"
	"idiom-api-services/api/console/config"
	"idiom-api-services/api/console/handlers"
	"idiom-api-services/api/console/middlewares"
	"idiom-api-services/packages/middleware"
	response "idiom-api-services/packages/response"
)

func Mount(mux *http.ServeMux) {
	auth := authmiddlewares.Authenticate(config.JWTSettings)

	// Organization routes
	mux.Handle("/organizations", auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.ListOrganizationsHandler(w, r)
		case http.MethodPost:
			middleware.Chain(
				middlewares.ValidateCreateOrganization(),
			)(http.HandlerFunc(handlers.CreateOrganizationHandler)).ServeHTTP(w, r)
		default:
			response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})))

	mux.Handle("/organizations/{oid}", auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			middleware.Chain(
				middlewares.AuthorizeOrg("member"),
			)(http.HandlerFunc(handlers.GetOrganizationHandler)).ServeHTTP(w, r)
		case http.MethodPut:
			middleware.Chain(
				middlewares.AuthorizeOrg("admin"),
				middlewares.ValidateUpdateOrganization(),
			)(http.HandlerFunc(handlers.UpdateOrganizationHandler)).ServeHTTP(w, r)
		case http.MethodDelete:
			middleware.Chain(
				middlewares.AuthorizeOrg("owner"),
			)(http.HandlerFunc(handlers.DeleteOrganizationHandler)).ServeHTTP(w, r)
		default:
			response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})))

	mux.Handle("PUT /organizations/{oid}/status", auth(
		middleware.Chain(
			middlewares.AuthorizeOrg("owner"),
			middlewares.ValidateStatus(),
		)(http.HandlerFunc(handlers.UpdateOrganizationStatusHandler)),
	))

	// Organization invitation routes
	mux.Handle("POST /organizations/{oid}/invitations/accept", auth(
		http.HandlerFunc(handlers.AcceptOrganizationInvitationHandler),
	))

	mux.Handle("POST /organizations/{oid}/invitations/decline", auth(
		http.HandlerFunc(handlers.DeclineOrganizationInvitationHandler),
	))

	// Organization member routes
	mux.Handle("GET /organizations/{oid}/members", auth(
		middleware.Chain(
			middlewares.AuthorizeOrg("admin"),
		)(http.HandlerFunc(handlers.ListOrganizationMembersHandler)),
	))

	mux.Handle("POST /organizations/{oid}/members/invite", auth(
		middleware.Chain(
			middlewares.AuthorizeOrg("admin"),
			middlewares.ValidateInviteMember(),
		)(http.HandlerFunc(handlers.InviteOrganizationMemberHandler)),
	))

	mux.Handle("PUT /organizations/{oid}/members/{uid}/status", auth(
		middleware.Chain(
			middlewares.AuthorizeOrg("admin"),
			middlewares.ValidateStatus(),
		)(http.HandlerFunc(handlers.UpdateOrganizationMemberStatusHandler)),
	))

	mux.Handle("DELETE /organizations/{oid}/members/{uid}", auth(
		middleware.Chain(
			middlewares.AuthorizeOrg("admin"),
		)(http.HandlerFunc(handlers.DeleteOrganizationMemberHandler)),
	))

	// Organization project routes
	mux.Handle("/organizations/{oid}/projects", auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.ListOrganizationProjectsHandler(w, r)
		case http.MethodPost:
			middleware.Chain(
				middlewares.ValidateCreateProject(),
			)(http.HandlerFunc(handlers.CreateOrganizationProjectHandler)).ServeHTTP(w, r)
		default:
			response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})))

	mux.Handle("/organizations/{oid}/projects/{pid}", auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetOrganizationProjectHandler(w, r)
		case http.MethodPut:
			middleware.Chain(
				middlewares.ValidateUpdateProject(),
			)(http.HandlerFunc(handlers.UpdateOrganizationProjectHandler)).ServeHTTP(w, r)
		case http.MethodDelete:
			handlers.DeleteOrganizationProjectHandler(w, r)
		default:
			response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})))
}
