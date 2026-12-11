package handlers

import (
	"errors"
	authmiddlewares "idiom-api-services/api/auth/middlewares"
	"idiom-api-services/api/console/config"
	"idiom-api-services/domains/projects"
	"idiom-api-services/packages/request"
	response "idiom-api-services/packages/response"
	"log"
	"net/http"
)

func ListOrganizationProjectsHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		log.Printf("console organization projects list failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	if organizationID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID is required")
		return
	}

	projectList, err := config.Projects.ListByOrganizationID(
		r.Context(),
		organizationID,
		user.IdentityID,
	)
	if err != nil {
		log.Printf(
			"console organization projects list failed identity=%q organization=%q: %v",
			user.IdentityID,
			organizationID,
			err,
		)
		response.Error(w, http.StatusInternalServerError, "Failed to list projects")
		return
	}

	log.Printf(
		"console organization projects list succeeded identity=%q organization=%q count=%d",
		user.IdentityID,
		organizationID,
		len(projectList),
	)

	response.OK(w, "Projects retrieved", projectList)
}

func CreateOrganizationProjectHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		log.Printf("console project create failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	if organizationID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID is required")
		return
	}

	req := request.Get(r, "payload").(*projects.CreateInput)

	project, err := config.Projects.Create(
		r.Context(),
		organizationID,
		user.IdentityID,
		*req,
	)
	if err != nil {
		log.Printf(
			"console project create failed identity=%q organization=%q: %v",
			user.IdentityID,
			organizationID,
			err,
		)

		switch {
		case errors.Is(err, projects.ErrProjectNameRequired):
			response.Error(w, http.StatusBadRequest, "Project name is required")
		case errors.Is(err, projects.ErrProjectNotFound):
			response.Error(w, http.StatusNotFound, "Organization not found")
		default:
			response.Error(w, http.StatusInternalServerError, "Failed to create project")
		}

		return
	}

	log.Printf(
		"console project create succeeded identity=%q organization=%q project=%q",
		user.IdentityID,
		organizationID,
		project.ID,
	)

	response.Created(w, "Project created", project)
}

func GetOrganizationProjectHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		log.Printf("console project get failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	projectID := r.PathValue("pid")

	if organizationID == "" || projectID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID and project ID are required")
		return
	}

	project, err := config.Projects.Get(
		r.Context(),
		organizationID,
		projectID,
		user.IdentityID,
	)
	if err != nil {
		if errors.Is(err, projects.ErrProjectNotFound) {
			response.Error(w, http.StatusNotFound, "Project not found")
			return
		}

		log.Printf(
			"console project get failed identity=%q organization=%q project=%q: %v",
			user.IdentityID,
			organizationID,
			projectID,
			err,
		)
		response.Error(w, http.StatusInternalServerError, "Failed to get project")
		return
	}

	response.OK(w, "Project retrieved", project)
}

func UpdateOrganizationProjectHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		log.Printf("console project update failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	projectID := r.PathValue("pid")

	if organizationID == "" || projectID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID and project ID are required")
		return
	}

	req := request.Get(r, "payload").(*projects.UpdateInput)

	project, err := config.Projects.Update(
		r.Context(),
		organizationID,
		projectID,
		user.IdentityID,
		*req,
	)
	if err != nil {
		log.Printf(
			"console project update failed identity=%q organization=%q project=%q: %v",
			user.IdentityID,
			organizationID,
			projectID,
			err,
		)

		switch {
		case errors.Is(err, projects.ErrProjectNameRequired):
			response.Error(w, http.StatusBadRequest, "Project name is required")
		case errors.Is(err, projects.ErrProjectNotFound):
			response.Error(w, http.StatusNotFound, "Project not found")
		default:
			response.Error(w, http.StatusInternalServerError, "Failed to update project")
		}

		return
	}

	log.Printf(
		"console project update succeeded identity=%q organization=%q project=%q",
		user.IdentityID,
		organizationID,
		projectID,
	)

	response.OK(w, "Project updated", project)
}

func DeleteOrganizationProjectHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := request.Get(r, "user").(*authmiddlewares.AuthUser)
	if !ok || user == nil {
		log.Printf("console project delete failed: missing authenticated user")
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	organizationID := r.PathValue("oid")
	projectID := r.PathValue("pid")

	if organizationID == "" || projectID == "" {
		response.Error(w, http.StatusBadRequest, "Organization ID and project ID are required")
		return
	}

	if err := config.Projects.Delete(
		r.Context(),
		organizationID,
		projectID,
		user.IdentityID,
	); err != nil {
		log.Printf(
			"console project delete failed identity=%q organization=%q project=%q: %v",
			user.IdentityID,
			organizationID,
			projectID,
			err,
		)

		if errors.Is(err, projects.ErrProjectNotFound) {
			response.Error(w, http.StatusNotFound, "Project not found")
			return
		}

		response.Error(w, http.StatusInternalServerError, "Failed to delete project")
		return
	}

	log.Printf(
		"console project delete succeeded identity=%q organization=%q project=%q",
		user.IdentityID,
		organizationID,
		projectID,
	)

	response.NoContent(w)
}
