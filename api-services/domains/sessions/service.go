package sessions

import (
	"context"
	"idiom-api-services/domains/identities"
	"idiom-api-services/packages/crypto"
	"idiom-api-services/packages/database/postgres"
	"time"
)

type Service struct {
	repo *Repository
}

func NewService(db *postgres.Postgres) *Service {
	return &Service{repo: NewRepository(db)}
}

const (
	refreshTokenLength = 32
)

type SessionTokens struct {
	AccessToken  string
	RefreshToken string
	SessionID    string
	IdentityID   string
	ProjectID    string
}

type SessionToken struct {
	SessionID  string
	IdentityID string
	ProjectID  string
}

func (s *Service) Create(ctx context.Context, identity *identities.Identity, ip string, userAgent string) (*Session, error) {
	sessionID := crypto.GenerateID("sid_")

	now := time.Now().UTC()
	session := &Session{
		ID:         sessionID,
		IdentityID: identity.ID,
		IP:         ip,
		UserAgent:  userAgent,
		ExpiresAt:  now.Add(30 * 24 * time.Hour),
	}

	if err := s.repo.Create(ctx, session); err != nil {
		return nil, err
	}

	return session, nil
}

func (s *Service) IssueToken(ctx context.Context, sessionID, identityID, projectID, verificationSecret string) (string, error) {
	return crypto.EncryptJSON(SessionToken{
		SessionID:  sessionID,
		IdentityID: identityID,
		ProjectID:  projectID,
	}, verificationSecret)
}

func (s *Service) DecodeSession(ctx context.Context, token, verificationSecret string) *SessionToken {
	var session SessionToken
	err := crypto.DecryptJSON(token, verificationSecret, &session)

	if err != nil {
		return nil
	}

	sessionData, err := s.repo.GetBySessionID(ctx, session.SessionID)
	if err != nil || sessionData == nil {
		return nil
	}

	if session.IdentityID != sessionData.IdentityID || sessionData.ExpiresAt.Before(time.Now()) {
		return nil
	}
	return &session
}

func (s *Service) Revoke(ctx context.Context, sessionID string) (bool, error) {
	return s.repo.RevokeSession(ctx, sessionID)
}

func (s *Service) RevokeAll(ctx context.Context, identityID string) (int64, error) {
	return s.repo.RevokeAllSessions(ctx, identityID)
}

func Validate(ctx context.Context, repo *Repository) {

}
