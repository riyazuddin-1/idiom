package handlers

import (
	"errors"
	"idiom-api-services/api/auth/config"
	"idiom-api-services/api/auth/helpers"
	"idiom-api-services/api/auth/middlewares"
	"idiom-api-services/domains/identities"
	"idiom-api-services/domains/projects"
	"idiom-api-services/packages/crypto"
	"idiom-api-services/packages/jwt"
	"idiom-api-services/packages/request"
	response "idiom-api-services/packages/response"
	"log"
	"net/http"
	"time"
)

type loginCodeScope struct {
	Operation  string `json:"operation"`
	ProjectID  string `json:"pid"`
	IdentityID string `json:"sub"`
	SessionID  string `json:"sid"`
	ExpiresAt  int64  `json:"exp"`
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	project, ok := request.Get(r, "project").(*projects.Project)
	if !ok || project == nil {
		response.Error(w, http.StatusInternalServerError, "Project is not configured")
		return
	}
	req := request.Get(r, "payload").(*middlewares.LoginRequest)
	projectID := project.ID

	identity, ok, err := config.Identities.Login(r.Context(), projectID, req.Email, req.Password)
	if err != nil || !ok {
		log.Printf("login failed project=%q email=%q", projectID, req.Email)
		response.Error(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	if config.JWTSettings == nil {
		response.Error(w, http.StatusInternalServerError, "JWT settings are not configured")
		return
	}

	session, err := config.Sessions.Create(
		r.Context(),
		identity,
		r.RemoteAddr,
		r.UserAgent(),
	)
	if err != nil {
		log.Printf("login session start failed project=%q email=%q identity=%q: %v", projectID, req.Email, identity.ID, err)
		response.Error(w, http.StatusInternalServerError, "Failed to start session")
		return
	}

	code, err := crypto.EncryptJSON(loginCodeScope{
		Operation:  config.OperationLogin,
		ProjectID:  identity.ProjectID,
		IdentityID: identity.ID,
		SessionID:  session.ID,
		ExpiresAt:  time.Now().UTC().Add(60 * time.Second).Unix(),
	}, config.VerificationSecret)
	if err != nil {
		log.Printf("login code creation failed project=%q email=%q identity=%q session=%q: %v", projectID, req.Email, identity.ID, session.ID, err)
		response.Error(w, http.StatusInternalServerError, "Failed to start session")
		return
	}

	log.Printf("login succeeded project=%q email=%q identity=%q session=%q", projectID, req.Email, identity.ID, session.ID)

	if response.Redirect(w, r, project.RedirectURLs, code) {
		return
	}

	response.OK(w, "Login successful", map[string]interface{}{
		"code": code,
		"user": map[string]string{
			"email": identity.Email,
		},
	})
}

func SessionTokenHandler(w http.ResponseWriter, r *http.Request) {
	req := request.Get(r, "payload").(*middlewares.TokenRequest)

	project, ok, err := config.Projects.ResolveActive(
		r.Context(),
		req.ProjectID,
	)
	if err != nil {
		log.Printf(
			"token exchange project resolution errored project=%q: %v",
			req.ProjectID,
			err,
		)
		response.Error(
			w,
			http.StatusInternalServerError,
			"Failed to resolve project",
		)
		return
	}

	if !ok {
		log.Printf(
			"token exchange failed project=%q: project not found",
			req.ProjectID,
		)
		response.Error(
			w,
			http.StatusUnauthorized,
			"Invalid authorization code",
		)
		return
	}

	var payload loginCodeScope

	if err := crypto.DecryptJSON(
		req.Code,
		config.VerificationSecret,
		&payload,
	); err != nil {
		log.Printf(
			"token exchange failed project=%q: invalid code: %v",
			project.ID,
			err,
		)
		response.Error(
			w,
			http.StatusUnauthorized,
			"Invalid authorization code",
		)
		return
	}

	if payload.Operation != config.OperationLogin ||
		payload.ProjectID != project.ID ||
		payload.IdentityID == "" ||
		payload.SessionID == "" ||
		payload.ExpiresAt < time.Now().UTC().Unix() {

		log.Printf(
			"token exchange failed route_project=%q code_project=%q identity=%q session=%q operation=%q",
			project.ID,
			payload.ProjectID,
			payload.IdentityID,
			payload.SessionID,
			payload.Operation,
		)

		response.Error(
			w,
			http.StatusUnauthorized,
			"Invalid authorization code",
		)
		return
	}

	sessionToken, err := config.Sessions.IssueToken(r.Context(), payload.SessionID, payload.IdentityID, payload.ProjectID, config.VerificationSecret)
	if err != nil {
		log.Printf(
			"token exchange issue failed project=%q session=%q identity=%q: %v",
			project.ID,
			payload.SessionID,
			payload.IdentityID,
			err,
		)
		response.Error(
			w,
			http.StatusInternalServerError,
			"Failed to issue tokens",
		)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Path:     "/api/v1/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteNoneMode,
	})

	log.Printf(
		"token exchange succeeded project=%q identity=%q session=%q",
		project.ID,
		payload.SessionID,
		payload.IdentityID,
	)

	accessToken, err := config.JWTSettings.CreateToken(jwt.CustomClaims{
		"sid": payload.SessionID,
		"sub": payload.IdentityID,
		"pid": payload.ProjectID,
	})

	response.OK(w, "Token issued successfully", map[string]interface{}{
		"accessToken": accessToken,
	})
}

func TokenHandler(w http.ResponseWriter, r *http.Request) {
	var sessionToken string
	cookie, err := r.Cookie("session_token")
	if err == nil && cookie.Value != "" {
		sessionToken = cookie.Value
	}

	session := config.Sessions.DecodeSession(r.Context(), sessionToken, config.VerificationSecret)

	if session == nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	accessToken, err := config.JWTSettings.CreateToken(jwt.CustomClaims{
		"sid": session.SessionID,
		"sub": session.IdentityID,
		"pid": session.ProjectID,
	})

	response.OK(w, "Token issued successfully", map[string]interface{}{
		"accessToken": accessToken,
	})
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*middlewares.AuthUser)

	if !ok || user == nil {
		log.Printf("logout failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	revoked, err := config.Sessions.Revoke(r.Context(), user.SessionID)

	if err != nil || !revoked {
		log.Printf("logout failed project=%q identity=%q session=%q: %v", user.ProjectID, user.IdentityID, user.SessionID, err)
		response.Error(w, http.StatusInternalServerError, "Failed to logout")
		return
	}

	log.Printf("logout succeeded project=%q identity=%q session=%q", user.ProjectID, user.IdentityID, user.SessionID)

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/api/v1/",
		HttpOnly: true,
		Secure:   true,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	})

	response.OK(w, "Logout successful", nil)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	req := request.Get(r, "payload").(*middlewares.RegisterRequest)
	project, ok := request.Get(r, "project").(*projects.Project)
	if !ok || project == nil {
		response.Error(w, http.StatusInternalServerError, "Project is not configured")
		return
	}
	projectID := project.ID

	identity, err := config.Identities.Register(r.Context(), identities.RegisterInput{
		ProjectID:   projectID,
		Email:       req.Email,
		Password:    req.Password,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		DisplayName: req.DisplayName,
		AvatarURL:   req.AvatarURL,
	})
	if err != nil {
		log.Printf("register failed project=%q email=%q: %v", projectID, req.Email, err)
		response.Error(w, http.StatusInternalServerError, "Failed to register user")
		return
	}

	log.Printf("register succeeded project=%q email=%q identity=%q", projectID, req.Email, identity.ID)

	// Temporarily disabled until production email delivery is configured.
	// if err := helpers.SendVerificationEmail(r.Context(), h.config, identity); err != nil {
	// 	log.Printf("failed to send verification email to %s: %v", identity.Email, err)
	// 	response.Error(w, http.StatusInternalServerError, "Failed to send verification email")
	// 	return
	// }

	response.Created(w, "User registered successfully", identity)
}

func VerifyHandler(w http.ResponseWriter, r *http.Request) {
	scope := request.Query(r, "scope")
	if scope == "" {
		log.Printf("email verification failed: missing scope")
		response.Error(w, http.StatusBadRequest, "Missing verification scope")
		return
	}

	var payload helpers.Scope
	if err := crypto.DecryptJSON(scope, config.VerificationSecret, &payload); err != nil {
		log.Printf("email verification failed: invalid scope: %v", err)
		response.Error(w, http.StatusBadRequest, "Invalid verification scope")
		return
	}

	if payload.Operation != config.OperationEmailVerification {
		log.Printf("email verification failed project=%q email=%q: invalid operation %q", payload.ProjectID, payload.Email, payload.Operation)
		response.Error(w, http.StatusBadRequest, "Invalid verification scope")
		return
	}

	if payload.ProjectID == "" {
		log.Printf("email verification failed email=%q: missing project", payload.Email)
		response.Error(w, http.StatusBadRequest, "Invalid verification scope")
		return
	}

	if err := config.Identities.VerifyEmail(r.Context(), payload.ProjectID, payload.Email); err != nil {
		log.Printf("email verification failed project=%q email=%q: %v", payload.ProjectID, payload.Email, err)
		response.Error(w, http.StatusInternalServerError, "Failed to verify email")
		return
	}

	log.Printf("email verification succeeded project=%q email=%q", payload.ProjectID, payload.Email)

	response.OK(w, "Email verified successfully", nil)
}

func SendPasswordResetHandler(w http.ResponseWriter, r *http.Request) {
	req := request.Get(r, "payload").(*middlewares.PasswordResetEmailRequest)
	project, ok := request.Get(r, "project").(*projects.Project)
	if !ok || project == nil {
		response.Error(w, http.StatusInternalServerError, "Project is not configured")
		return
	}
	projectID := project.ID

	if err := helpers.SendPasswordResetEmail(r.Context(), projectID, req.Email); err != nil {
		log.Printf("failed to send password reset email to %s: %v", req.Email, err)
		response.Error(w, http.StatusInternalServerError, "Failed to send password reset email")
		return
	}

	log.Printf("password reset request succeeded project=%q email=%q", projectID, req.Email)

	response.OK(w, "Password reset email sent", nil)
}

func UpdatePasswordHandler(w http.ResponseWriter, r *http.Request) {
	req := request.Get(r, "payload").(*middlewares.PasswordResetRequest)
	var payload helpers.Scope
	if err := crypto.DecryptJSON(req.Scope, config.VerificationSecret, &payload); err != nil {
		log.Printf("password update failed: invalid scope: %v", err)
		response.Error(w, http.StatusBadRequest, "Invalid password reset scope")
		return
	}

	if payload.Operation != config.OperationPasswordReset {
		log.Printf("password update failed project=%q email=%q: invalid operation %q", payload.ProjectID, payload.Email, payload.Operation)
		response.Error(w, http.StatusBadRequest, "Invalid password reset scope")
		return
	}

	project, ok := request.Get(r, "project").(*projects.Project)
	if !ok || project == nil || payload.ProjectID != project.ID {
		projectID := ""
		if ok {
			projectID = project.ID
		}
		log.Printf("password update failed route_project=%q scope_project=%q email=%q", projectID, payload.ProjectID, payload.Email)
		response.Error(w, http.StatusBadRequest, "Invalid password reset scope")
		return
	}
	projectID := project.ID

	if err := config.Identities.UpdatePassword(r.Context(), projectID, payload.Email, req.Password); err != nil {
		log.Printf("password update failed project=%q email=%q: %v", projectID, payload.Email, err)
		response.Error(w, http.StatusInternalServerError, "Failed to update password")
		return
	}

	log.Printf("password update succeeded project=%q email=%q", projectID, payload.Email)

	response.OK(w, "Password updated successfully", nil)
}

// User
func GetCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*middlewares.AuthUser)
	if !ok || user == nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	identity, err := config.Identities.GetByID(r.Context(), user.IdentityID)
	if err != nil {
		if errors.Is(err, identities.ErrIdentityNotFound) {
			response.Error(w, http.StatusNotFound, "User not found")
			return
		}
		log.Printf("current user read failed identity=%q: %v", user.IdentityID, err)
		response.Error(w, http.StatusInternalServerError, "Failed to fetch user")
		return
	}

	response.OK(w, "User fetched successfully", identity)
}

func UpdateCurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*middlewares.AuthUser)
	if !ok || user == nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	req, ok := request.Get(r, "payload").(*middlewares.UpdateProfileRequest)
	if !ok || req == nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	identity, err := config.Identities.UpdateProfile(r.Context(), user.IdentityID, identities.UpdateProfileInput{
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		DisplayName: req.DisplayName,
	})
	if err != nil {
		switch {
		case errors.Is(err, identities.ErrIdentityNotFound):
			response.Error(w, http.StatusNotFound, "User not found")
		case errors.Is(err, identities.ErrInvalidProfile):
			response.Error(w, http.StatusBadRequest, "Invalid profile details")
		default:
			log.Printf("current user update failed identity=%q: %v", user.IdentityID, err)
			response.Error(w, http.StatusInternalServerError, "Failed to update user")
		}
		return
	}

	response.OK(w, "Profile updated successfully", identity)
}
