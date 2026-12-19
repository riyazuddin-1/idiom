package organizations

import (
	"context"
	"errors"
	"idiom-api-services/packages/database/postgres"
	"strings"
)

var (
	ErrInvalidMemberStatus = errors.New("invalid_member_status")
	ErrInvalidMemberRole   = errors.New("invalid_member_role")
	ErrMemberNotFound      = errors.New("member_not_found")
	ErrInviteeNotFound     = errors.New("invitee_not_found")
	ErrAlreadyMember       = errors.New("already_member")
	ErrAlreadyInvited      = errors.New("already_invited")
	ErrInvitationNotFound  = errors.New("invitation_not_found")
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

func (s *MemberService) Invite(
	ctx context.Context,
	organizationID string,
	projectID string,
	inviterID string,
	input InviteMemberInput,
) (*OrgMember, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	role := strings.ToLower(strings.TrimSpace(input.Role))
	if role == "" {
		role = "member"
	}
	if role != "member" && role != "admin" {
		return nil, ErrInvalidMemberRole
	}

	return s.repo.InviteByEmail(ctx, organizationID, projectID, inviterID, email, role)
}

func (s *MemberService) AcceptInvitation(
	ctx context.Context,
	organizationID string,
	identityID string,
) (*OrgMember, error) {
	return s.repo.AcceptInvitation(ctx, organizationID, identityID)
}

func (s *MemberService) DeclineInvitation(
	ctx context.Context,
	organizationID string,
	identityID string,
) error {
	return s.repo.DeclineInvitation(ctx, organizationID, identityID)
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

	return s.repo.UpdateStatus(ctx, organizationID, identityID, status)
}

func (s *MemberService) Delete(
	ctx context.Context,
	organizationID string,
	identityID string,
) error {
	return s.repo.Delete(ctx, organizationID, identityID)
}
