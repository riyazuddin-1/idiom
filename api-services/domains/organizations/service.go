package organizations

import (
	"context"
	"errors"
	"strings"

	"idiom-api-services/packages/crypto"
	"idiom-api-services/packages/database/postgres"
)

type Service struct {
	repo *Repository
}

func NewService(db *postgres.Postgres) *Service {
	return &Service{repo: NewRepository(db)}
}

var (
	ErrNameRequired  = errors.New("org_name_required")
	ErrInvalidStatus = errors.New("invalid_org_status")
	ErrNotFound      = errors.New("org_not_found")
)

type CreateInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type UpdateInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (s *Service) ListByIdentityID(ctx context.Context, identityID string) ([]Organization, error) {
	return s.repo.ListByIdentityID(ctx, identityID)
}

func (s *Service) GetByID(ctx context.Context, identityID, organizationID string) (*Organization, error) {
	return s.repo.GetByID(ctx, identityID, organizationID)
}

func (s *Service) Create(
	ctx context.Context,
	identityID string,
	input CreateInput,
) (*Organization, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrNameRequired
	}

	slug := strings.TrimSpace(strings.ToLower(input.Slug))
	if slug == "" {
		slug = buildSlug(name)
	}

	organization := &Organization{
		ID:     crypto.GenerateID("org_"),
		Name:   name,
		Slug:   slug,
		Status: "active",
	}

	if err := s.repo.Create(ctx, organization, identityID); err != nil {
		return nil, err
	}

	return organization, nil
}

func (s *Service) Update(
	ctx context.Context,
	identityID string,
	organizationID string,
	input UpdateInput,
) (*Organization, error) {
	name := strings.TrimSpace(input.Name)
	slug := strings.TrimSpace(strings.ToLower(input.Slug))

	if name == "" {
		return nil, ErrNameRequired
	}

	if slug == "" {
		slug = buildSlug(name)
	}

	organization, err := s.repo.Update(
		ctx,
		organizationID,
		identityID,
		name,
		slug,
	)
	if err != nil {
		return nil, err
	}

	return organization, nil
}

func (s *Service) UpdateStatus(
	ctx context.Context,
	identityID string,
	organizationID string,
	status string,
) (*Organization, error) {
	status = strings.TrimSpace(strings.ToLower(status))

	if status != "active" && status != "inactive" {
		return nil, ErrInvalidStatus
	}

	organization, err := s.repo.UpdateStatus(
		ctx,
		organizationID,
		identityID,
		status,
	)
	if err != nil {
		return nil, err
	}

	return organization, nil
}

func (s *Service) Delete(
	ctx context.Context,
	identityID string,
	organizationID string,
) error {
	return s.repo.Delete(ctx, organizationID, identityID)
}

func buildSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))

	var builder strings.Builder
	lastWasDash := false

	for _, char := range slug {
		switch {
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char)
			lastWasDash = false
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
			lastWasDash = false
		case !lastWasDash:
			builder.WriteRune('-')
			lastWasDash = true
		}
	}

	return strings.Trim(builder.String(), "-")
}
