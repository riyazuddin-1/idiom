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

func ListOrganizationMembersHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := authmiddlewares.UserFromContext(r.Context())
	if !ok {
		log.Printf("console organization members list failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	if organizationID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID is required")
		return
	}

	members, err := organizations.ListMembersByOrganizationID(
		r.Context(),
		config.MemberRepo,
		organizationID,
	)
	if err != nil {
		log.Printf(
			"console organization members list failed identity=%q organization=%q: %v",
			user.IdentityID,
			organizationID,
			err,
		)
		response.Error(w, http.StatusInternalServerError, "Failed to list organization members")
		return
	}

	log.Printf(
		"console organization members list succeeded identity=%q organization=%q count=%d",
		user.IdentityID,
		organizationID,
		len(members),
	)

	response.OK(w, "Organization members retrieved", members)
}

func UpdateOrganizationMemberStatusHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := authmiddlewares.UserFromContext(r.Context())
	if !ok {
		log.Printf("console organization member status update failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	identityID := r.PathValue("uid")

	if organizationID == "" || identityID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID and identity ID are required")
		return
	}

	req := request.Get(r, "payload").(*middlewares.StatusPayload)

	member, err := organizations.UpdateMemberStatus(
		r.Context(),
		config.MemberRepo,
		organizationID,
		identityID,
		req.Status,
	)
	if err != nil {
		log.Printf(
			"console organization member status update failed identity=%q organization=%q member=%q: %v",
			user.IdentityID,
			organizationID,
			identityID,
			err,
		)

		switch {
		case errors.Is(err, organizations.ErrInvalidMemberStatus):
			response.Error(w, http.StatusBadRequest, "Invalid member status")
		case errors.Is(err, organizations.ErrMemberNotFound):
			response.Error(w, http.StatusNotFound, "Member not found")
		default:
			response.Error(w, http.StatusInternalServerError, "Failed to update member status")
		}

		return
	}

	log.Printf(
		"console organization member status update succeeded identity=%q organization=%q member=%q status=%q",
		user.IdentityID,
		organizationID,
		identityID,
		member.Status,
	)

	response.OK(w, "Member status updated", member)
}

func DeleteOrganizationMemberHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := authmiddlewares.UserFromContext(r.Context())
	if !ok {
		log.Printf("console organization member delete failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	identityID := r.PathValue("uid")

	if organizationID == "" || identityID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID and identity ID are required")
		return
	}

	if err := organizations.DeleteMember(
		r.Context(),
		config.MemberRepo,
		organizationID,
		identityID,
	); err != nil {
		log.Printf(
			"console organization member delete failed identity=%q organization=%q member=%q: %v",
			user.IdentityID,
			organizationID,
			identityID,
			err,
		)

		if errors.Is(err, organizations.ErrMemberNotFound) {
			response.Error(w, http.StatusNotFound, "Member not found")
			return
		}

		response.Error(w, http.StatusInternalServerError, "Failed to delete organization member")
		return
	}

	log.Printf(
		"console organization member delete succeeded identity=%q organization=%q member=%q",
		user.IdentityID,
		organizationID,
		identityID,
	)

	response.NoContent(w)
}
