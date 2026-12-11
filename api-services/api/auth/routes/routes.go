package api

import (
	"net/http"

	"idiom-api-services/api/auth/config"
	"idiom-api-services/api/auth/handlers"
	"idiom-api-services/api/auth/middlewares"
	"idiom-api-services/packages/middleware"
	response "idiom-api-services/packages/response"
)

func Mount(mux *http.ServeMux) {
	mux.Handle("POST /{project_id}/login", middleware.Chain(
		middlewares.ValidateLoginRequest(),
		middlewares.VerifyProject(config.Projects),
	)(http.HandlerFunc(handlers.LoginHandler)))

	mux.Handle("POST /session/token", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		middleware.Chain(
			middlewares.ValidateTokenRequest(),
			middlewares.VerifyProject(config.Projects),
		)(http.HandlerFunc(handlers.SessionTokenHandler))
	}))

	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		handlers.TokenHandler(w, r)
	})

	mux.Handle(
		"POST /logout",
		middlewares.Authenticate(config.JWTSettings)(
			http.HandlerFunc(handlers.LogoutHandler),
		),
	)

	mux.Handle(
		"POST /{project_id}/register",
		middleware.Chain(
			middlewares.ValidateRegisterRequest(),
			middlewares.VerifyProject(config.Projects),
		)(http.HandlerFunc(handlers.RegisterHandler)),
	)

	mux.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		handlers.VerifyHandler(w, r)
	})

	mux.HandleFunc("/{project_id}/password-reset", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			middleware.Chain(
				middlewares.ValidatePasswordResetEmailRequest(),
				middlewares.VerifyProject(config.Projects),
			)(http.HandlerFunc(handlers.SendPasswordResetHandler)).ServeHTTP(w, r)
			return
		case http.MethodPost:
			middleware.Chain(
				middlewares.ValidatePasswordResetRequest(),
				middlewares.VerifyProject(config.Projects),
			)(http.HandlerFunc(handlers.UpdatePasswordHandler)).ServeHTTP(w, r)
			return
		default:
			response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	mux.Handle("/me", middlewares.Authenticate(config.JWTSettings)(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				handlers.GetCurrentUserHandler(w, r)
			case http.MethodPut:
				handlers.UpdateCurrentUserHandler(w, r)
			default:
				response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
			}
		}),
	))
}
