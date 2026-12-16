package identities

import (
	"context"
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

type RegisterInput struct {
	ProjectID   string
	Email       string
	Password    string
	FirstName   string
	LastName    string
	DisplayName string
	AvatarURL   string
}

func (s *Service) Login(ctx context.Context, projectID, email, password string) (*Identity, bool, error) {
	identity, err := s.repo.GetIdentityByEmail(ctx, projectID, email)
	if err != nil {
		return nil, false, err
	}

	if identity.PasswordHash == nil {
		return nil, false, nil
	}

	if !identity.EmailVerified {
		return nil, false, nil
	}

	if !crypto.CheckPasswordHash(password, *identity.PasswordHash) {
		return nil, false, nil
	}

	return identity, true, nil
}

func (s *Service) VerifyEmail(ctx context.Context, projectID, email string) error {
	return s.repo.VerifyIdentityEmail(ctx, projectID, strings.ToLower(email))
}

func (s *Service) UpdatePassword(ctx context.Context, projectID, email, password string) error {
	hashedPassword, err := crypto.HashPassword(password)
	if err != nil {
		return err
	}

	return s.repo.UpdatePassword(ctx, projectID, strings.ToLower(email), hashedPassword)
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (*Identity, error) {
	hashedPassword, err := crypto.HashPassword(input.Password)

	if err != nil {
		return nil, err
	}

	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" {
		displayName = buildDisplayName(input.FirstName, input.LastName, input.Email)
	}

	identity := &Identity{
		ID:            crypto.GenerateID("uid_"),
		ProjectID:     input.ProjectID,
		Email:         strings.ToLower(strings.TrimSpace(input.Email)),
		EmailVerified: true,
		FirstName:     strings.TrimSpace(input.FirstName),
		LastName:      strings.TrimSpace(input.LastName),
		DisplayName:   displayName,
		AvatarURL:     strings.TrimSpace(input.AvatarURL),
		PasswordHash:  &hashedPassword,
	}

	err = s.repo.CreateIdentity(ctx, identity)
	if err != nil {
		return nil, err
	}

	return identity, nil
}

func (s *Service) GetByID(ctx context.Context, identityID string) (*Identity, error) {
	return s.repo.GetByID(ctx, identityID)
}

func (s *Service) UpdateProfile(ctx context.Context, identityID string, input UpdateProfileInput) (*Identity, error) {
	firstName := strings.TrimSpace(input.FirstName)
	lastName := strings.TrimSpace(input.LastName)
	displayName := strings.TrimSpace(input.DisplayName)

	if displayName == "" {
		displayName = strings.TrimSpace(strings.Join([]string{firstName, lastName}, " "))
	}
	if displayName == "" {
		return nil, ErrInvalidProfile
	}

	return s.repo.UpdateProfile(ctx, identityID, UpdateProfileInput{
		FirstName:   firstName,
		LastName:    lastName,
		DisplayName: displayName,
	})
}

func buildDisplayName(firstName, lastName, email string) string {
	name := strings.TrimSpace(strings.Join([]string{
		strings.TrimSpace(firstName),
		strings.TrimSpace(lastName),
	}, " "))
	if name != "" {
		return name
	}

	if at := strings.Index(email, "@"); at > 0 {
		return email[:at]
	}

	return email
}
