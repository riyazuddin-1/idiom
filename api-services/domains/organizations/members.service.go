package organizations

import (
	"context"
	"errors"
	"idiom-api-services/packages/database/postgres"
	"strings"
)

var (
	ErrInvalidMemberStatus = errors.New("invalid_member_status")
	ErrMemberNotFound      = errors.New("member_not_found")
)

type MemberService struct {
	repo *MemberRepository
}

func NewMemberService(db *postgres.Postgres) *MemberService {
	return &MemberService{repo: NewMemberRepository(db)}
}

func (s *MemberService) ListByOrganizationID(
	ctx context.Context,
	organizationID string,
) ([]OrgMember, error) {
	return s.repo.ListByOrganizationID(ctx, organizationID)
}

func (s *MemberService) GetMember(
	ctx context.Context,
	organizationID string,
	identityID string,
) (*OrgMember, error) {
	return s.repo.GetMember(ctx, organizationID, identityID)
}

func (s *MemberService) UpdateStatus(
	ctx context.Context,
	organizationID string,
	identityID string,
	status string,
) (*OrgMember, error) {
	status = strings.TrimSpace(strings.ToLower(status))

	if status != "active" && status != "inactive" {
		return nil, ErrInvalidMemberStatus
	}

	member, err := s.repo.UpdateStatus(
		ctx,
		organizationID,
		identityID,
		status,
	)
	if err != nil {
		return nil, err
	}

	return member, nil
}

func (s *MemberService) Delete(
	ctx context.Context,
	organizationID string,
	identityID string,
) error {
	return s.repo.Delete(ctx, organizationID, identityID)
}
