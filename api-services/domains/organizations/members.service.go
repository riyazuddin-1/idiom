package organizations

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrInvalidMemberStatus = errors.New("invalid_member_status")
	ErrMemberNotFound      = errors.New("member_not_found")
)

func ListMembersByOrganizationID(
	ctx context.Context,
	repo *MemberRepository,
	organizationID string,
) ([]OrgMember, error) {
	return repo.ListByOrganizationID(ctx, organizationID)
}

func UpdateMemberStatus(
	ctx context.Context,
	repo *MemberRepository,
	organizationID string,
	identityID string,
	status string,
) (*OrgMember, error) {
	status = strings.TrimSpace(strings.ToLower(status))

	if status != "active" && status != "inactive" {
		return nil, ErrInvalidMemberStatus
	}

	member, err := repo.UpdateStatus(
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

func DeleteMember(
	ctx context.Context,
	repo *MemberRepository,
	organizationID string,
	identityID string,
) error {
	return repo.Delete(ctx, organizationID, identityID)
}
