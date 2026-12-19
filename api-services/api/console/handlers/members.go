package handlers

import (
	"errors"
	authmiddlewares "idiom-api-services/api/auth/middlewares"
	"idiom-api-services/api/console/config"
	"idiom-api-services/api/console/middlewares"
	"idiom-api-services/domains/organizations"
	"idiom-api-services/packages/email"
	"idiom-api-services/packages/request"
	response "idiom-api-services/packages/response"
	"log"
	"net/http"
)

func ListOrganizationMembersHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		log.Printf("console organization members list failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	if organizationID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID is required")
		return
	}

	members, err := config.Members.ListByOrganizationID(
		r.Context(),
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
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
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

	member, err := config.Members.UpdateStatus(
		r.Context(),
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
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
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

	if err := config.Members.Delete(
		r.Context(),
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

func InviteOrganizationMemberHandler(w http.ResponseWriter, r *http.Request) {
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

	req := request.Get(r, "payload").(*organizations.InviteMemberInput)

	member, err := config.Members.Invite(r.Context(), organizationID, user.ProjectID, user.IdentityID, *req)
	if err != nil {
		switch {
		case errors.Is(err, organizations.ErrInvalidMemberRole):
			response.Error(w, http.StatusBadRequest, "Invalid member role")
		case errors.Is(err, organizations.ErrInviteeNotFound):
			response.Error(w, http.StatusNotFound, "User with that email was not found")
		case errors.Is(err, organizations.ErrAlreadyMember):
			response.Error(w, http.StatusConflict, "User is already a member")
		case errors.Is(err, organizations.ErrAlreadyInvited):
			response.Error(w, http.StatusConflict, "User has already been invited")
		default:
			log.Printf("console invite failed identity=%q organization=%q: %v", user.IdentityID, organizationID, err)
			response.Error(w, http.StatusInternalServerError, "Failed to invite member")
		}
		return
	}

	orgName := organizationID
	if org, err := config.Organizations.GetByID(r.Context(), user.IdentityID, organizationID); err == nil && org != nil {
		orgName = org.Name
	}

	if err := config.EmailSender.Send(r.Context(), email.Message{
		To:       member.Email,
		Subject:  "You've been invited to " + orgName + " on Idiom",
		TextBody: "You have been invited to join " + orgName + " as a " + member.Role + ". Open your Idiom Console and select Join in the organization switcher to accept.",
		HTMLBody: "<p>You have been invited to join <strong>" + orgName + "</strong> as a <strong>" + member.Role + "</strong>.</p><p>Open your Idiom Console and click <strong>Join</strong> in the organization switcher to accept.</p>",
	}); err != nil {
		log.Printf("console invite email failed organization=%q to=%q: %v", organizationID, member.Email, err)
	}

	response.Created(w, "Member invited", member)
}

func AcceptOrganizationInvitationHandler(w http.ResponseWriter, r *http.Request) {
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

	member, err := config.Members.AcceptInvitation(r.Context(), organizationID, user.IdentityID)
	if err != nil {
		if errors.Is(err, organizations.ErrInvitationNotFound) {
			response.Error(w, http.StatusNotFound, "Invitation not found")
			return
		}
		log.Printf("console invitation accept failed identity=%q organization=%q: %v", user.IdentityID, organizationID, err)
		response.Error(w, http.StatusInternalServerError, "Failed to accept invitation")
		return
	}

	response.OK(w, "Invitation accepted", member)
}

func DeclineOrganizationInvitationHandler(w http.ResponseWriter, r *http.Request) {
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

	if err := config.Members.DeclineInvitation(r.Context(), organizationID, user.IdentityID); err != nil {
		if errors.Is(err, organizations.ErrInvitationNotFound) {
			response.Error(w, http.StatusNotFound, "Invitation not found")
			return
		}
		log.Printf("console invitation decline failed identity=%q organization=%q: %v", user.IdentityID, organizationID, err)
		response.Error(w, http.StatusInternalServerError, "Failed to decline invitation")
		return
	}

	response.NoContent(w)
}
