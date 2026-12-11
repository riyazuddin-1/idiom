package handlers

import (
	"idiom-api-services/api/auth/config"
	response "idiom-api-services/packages/response"
	"net/http"
)

func NewJWKSHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if config.JWTSettings == nil {
			http.Error(w, "Signing key unavailable", http.StatusInternalServerError)
			return
		}

		keys, err := config.JWTSettings.PublicJWKS()
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Internal Server Error")
			return
		}

		w.Header().Set("Cache-Control", "public, max-age=300")
		response.JSON(w, http.StatusOK, keys)
	}
}
