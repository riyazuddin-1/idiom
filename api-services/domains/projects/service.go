package projects

import (
	"context"
	"errors"
	"idiom-api-services/packages/crypto"
	"idiom-api-services/packages/database/postgres"
	"strings"
)

type Service struct {
	repo *Repository
}

func NewService(db *postgres.Postgres) *Service {
	return &Service{repo: NewRepository(db)}
}

func (s *Service) IsActive(ctx context.Context, projectID string) (bool, error) {
	if projectID == "" {
		return false, nil
	}

	return s.repo.ActiveExists(ctx, projectID)
}

func (s *Service) ResolveActive(ctx context.Context, identifier string) (*Project, bool, error) {
	if identifier == "" {
		return nil, false, nil
	}

	project, err := s.repo.GetActiveByIdentifier(ctx, identifier)
	if err != nil {
		return nil, false, err
	}

	return project, project != nil, nil
}

var (
	ErrProjectNotFound      = errors.New("project_not_found")
	ErrProjectNameRequired  = errors.New("project_name_required")
	ErrInvalidProjectStatus = errors.New("invalid_project_status")
)

type CreateInput struct {
	Name           string        `json:"name"`
	Slug           string        `json:"slug"`
	Description    string        `json:"description"`
	AuthOptions    []string      `json:"auth_options"`
	RedirectURLs   []RedirectURL `json:"redirect_urls"`
	AllowedOrigins []string      `json:"allowed_origins"`
}

type UpdateInput struct {
	Name           string        `json:"name"`
	Slug           string        `json:"slug"`
	Description    string        `json:"description"`
	AuthOptions    []string      `json:"auth_options"`
	RedirectURLs   []RedirectURL `json:"redirect_urls"`
	AllowedOrigins []string      `json:"allowed_origins"`
}

func (s *Service) ListByOrganizationID(
	ctx context.Context,
	organizationID string,
	identityID string,
) ([]Project, error) {
	return s.repo.ListByOrganizationID(ctx, organizationID, identityID)
}

func (s *Service) Get(
	ctx context.Context,
	organizationID string,
	projectID string,
	identityID string,
) (*Project, error) {
	project, err := s.repo.GetByID(
		ctx,
		organizationID,
		projectID,
		identityID,
	)
	if err != nil {
		return nil, err
	}

	if project == nil {
		return nil, ErrProjectNotFound
	}

	return project, nil
}

func (s *Service) Create(
	ctx context.Context,
	organizationID string,
	identityID string,
	input CreateInput,
) (*Project, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrProjectNameRequired
	}

	slug := strings.TrimSpace(strings.ToLower(input.Slug))
	if slug == "" {
		slug = buildSlug(name)
	}

	project := &Project{
		ID:             crypto.GenerateID("prj_"),
		OrganizationID: organizationID,
		Name:           name,
		Slug:           slug,
		Description:    strings.TrimSpace(input.Description),
		Status:         "active",
		AuthOptions:    []string{"email"},
		RedirectURLs:   nonNilRedirectURLs(input.RedirectURLs),
		AllowedOrigins: nonNilStrings(input.AllowedOrigins),
	}

	if err := s.repo.Create(ctx, project, identityID); err != nil {
		return nil, err
	}

	return project, nil
}

func (s *Service) Update(
	ctx context.Context,
	organizationID string,
	projectID string,
	identityID string,
	input UpdateInput,
) (*Project, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrProjectNameRequired
	}

	slug := strings.TrimSpace(strings.ToLower(input.Slug))
	if slug == "" {
		slug = buildSlug(name)
	}

	project, err := s.repo.Update(
		ctx,
		organizationID,
		projectID,
		identityID,
		name,
		slug,
		strings.TrimSpace(input.Description),
		[]string{"email"},
		nonNilRedirectURLs(input.RedirectURLs),
		nonNilStrings(input.AllowedOrigins),
	)
	if err != nil {
		return nil, err
	}

	if project == nil {
		return nil, ErrProjectNotFound
	}

	return project, nil
}

func (s *Service) UpdateStatus(
	ctx context.Context,
	organizationID string,
	projectID string,
	identityID string,
	status string,
) (*Project, error) {
	status = strings.TrimSpace(strings.ToLower(status))

	if status != "active" && status != "inactive" {
		return nil, ErrInvalidProjectStatus
	}

	project, err := s.repo.UpdateStatus(
		ctx,
		organizationID,
		projectID,
		identityID,
		status,
	)
	if err != nil {
		return nil, err
	}

	if project == nil {
		return nil, ErrProjectNotFound
	}

	return project, nil
}

func (s *Service) Delete(
	ctx context.Context,
	organizationID string,
	projectID string,
	identityID string,
) error {
	return s.repo.Delete(
		ctx,
		organizationID,
		projectID,
		identityID,
	)
}

func buildSlug(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))

	var builder strings.Builder
	lastWasDash := false

	for _, char := range name {
		switch {
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char)
			lastWasDash = false

		case char >= '0' && char <= '9':
			builder.WriteRune(char)
			lastWasDash = false

		default:
			if !lastWasDash {
				builder.WriteRune('-')
				lastWasDash = true
			}
		}
	}

	return strings.Trim(builder.String(), "-")
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}

func nonNilRedirectURLs(values []RedirectURL) []RedirectURL {
	if values == nil {
		return []RedirectURL{}
	}

	return values
}
