package handlers

import (
	"errors"
	authmiddlewares "idiom-api-services/api/auth/middlewares"
	"idiom-api-services/api/console/config"
	"idiom-api-services/api/console/middlewares"
	"idiom-api-services/domains/organizations"
	"idiom-api-services/packages/request"
	response "idiom-api-services/packages/response"
	"log"
	"net/http"
)

func CreateOrganizationHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		log.Printf("console organization create failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	req := request.Get(r, "payload").(*organizations.CreateInput)

	organization, err := config.Organizations.Create(
		r.Context(),
		user.IdentityID,
		*req,
	)
	if err != nil {
		log.Printf(
			"console organization create failed identity=%q: %v",
			user.IdentityID,
			err,
		)

		if errors.Is(err, organizations.ErrNameRequired) {
			response.Error(w, http.StatusBadRequest, "Organization name is required")
			return
		}

		response.Error(w, http.StatusInternalServerError, "Failed to create organization")
		return
	}

	log.Printf(
		"console organization create succeeded identity=%q organization=%q",
		user.IdentityID,
		organization.ID,
	)

	response.Created(w, "Organization created", organization)
}

func UpdateOrganizationHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		log.Printf("console organization update failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	if organizationID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID is required")
		return
	}

	req := request.Get(r, "payload").(*organizations.UpdateInput)

	organization, err := config.Organizations.Update(
		r.Context(),
		user.IdentityID,
		organizationID,
		*req,
	)
	if err != nil {
		log.Printf(
			"console organization update failed identity=%q organization=%q: %v",
			user.IdentityID,
			organizationID,
			err,
		)

		response.Error(w, http.StatusInternalServerError, "Failed to update organization")
		return
	}

	log.Printf(
		"console organization update succeeded identity=%q organization=%q",
		user.IdentityID,
		organizationID,
	)

	response.OK(w, "Organization updated", organization)
}

func UpdateOrganizationStatusHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		log.Printf("console organization status update failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	if organizationID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID is required")
		return
	}

	req := request.Get(r, "payload").(*middlewares.StatusPayload)

	organization, err := config.Organizations.UpdateStatus(
		r.Context(),
		user.IdentityID,
		organizationID,
		req.Status,
	)
	if err != nil {
		log.Printf(
			"console organization status update failed identity=%q organization=%q: %v",
			user.IdentityID,
			organizationID,
			err,
		)

		response.Error(w, http.StatusBadRequest, "Invalid organization status")
		return
	}

	log.Printf(
		"console organization status update succeeded identity=%q organization=%q status=%q",
		user.IdentityID,
		organizationID,
		organization.Status,
	)

	response.OK(w, "Organization updated", organization)
}

func DeleteOrganizationHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		log.Printf("console organization delete failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	if organizationID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID is required")
		return
	}

	if err := config.Organizations.Delete(
		r.Context(),
		user.IdentityID,
		organizationID,
	); err != nil {
		log.Printf(
			"console organization delete failed identity=%q organization=%q: %v",
			user.IdentityID,
			organizationID,
			err,
		)

		response.Error(w, http.StatusNotFound, "Organization not found")
		return
	}

	log.Printf(
		"console organization delete succeeded identity=%q organization=%q",
		user.IdentityID,
		organizationID,
	)

	response.NoContent(w)
}

func GetOrganizationHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	if organizationID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID is required")
		return
	}

	organization, err := config.Organizations.GetByID(r.Context(), user.IdentityID, organizationID)
	if err != nil {
		if errors.Is(err, organizations.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "Organization not found")
			return
		}
		log.Printf("console organization get failed identity=%q organization=%q: %v", user.IdentityID, organizationID, err)
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve organization")
		return
	}

	response.OK(w, "Organization retrieved", organization)
}
