package organizations

import (
	"context"

	"idiom-api-services/packages/database/postgres"
)

type MemberRepository struct {
	db *postgres.Postgres
}

func NewMemberRepository(db *postgres.Postgres) *MemberRepository {
	return &MemberRepository{db: db}
}

func (r *MemberRepository) ListByOrganizationID(
	ctx context.Context,
	organizationID string,
) ([]OrgMember, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			organization_id,
			identity_id,
			role,
			status,
			invited_by,
			joined_at
		FROM org_members
		WHERE organization_id = $1
		ORDER BY joined_at DESC
	`, organizationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := make([]OrgMember, 0)

	for rows.Next() {
		var member OrgMember

		if err := rows.Scan(
			&member.OrganizationID,
			&member.IdentityID,
			&member.Role,
			&member.Status,
			&member.InvitedBy,
			&member.JoinedAt,
		); err != nil {
			return nil, err
		}

		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return members, nil
}

func (r *MemberRepository) GetMember(
	ctx context.Context,
	organizationID string,
	identityID string,
) (*OrgMember, error) {
	row := r.db.QueryRow(ctx, `
		SELECT
			organization_id,
			identity_id,
			role,
			status,
			invited_by,
			joined_at
		FROM org_members
		WHERE organization_id = $1
			AND identity_id = $2
	`, organizationID, identityID)

	var member OrgMember
	if err := row.Scan(
		&member.OrganizationID,
		&member.IdentityID,
		&member.Role,
		&member.Status,
		&member.InvitedBy,
		&member.JoinedAt,
	); err != nil {
		return nil, ErrMemberNotFound
	}

	return &member, nil
}

func (r *MemberRepository) UpdateStatus(
	ctx context.Context,
	organizationID string,
	identityID string,
	status string,
) (*OrgMember, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE org_members
		SET status = $3
		WHERE organization_id = $1
			AND identity_id = $2
		RETURNING
			organization_id,
			identity_id,
			role,
			status,
			invited_by,
			joined_at
	`,
		organizationID,
		identityID,
		status,
	)

	var member OrgMember

	if err := row.Scan(
		&member.OrganizationID,
		&member.IdentityID,
		&member.Role,
		&member.Status,
		&member.InvitedBy,
		&member.JoinedAt,
	); err != nil {
		return nil, ErrMemberNotFound
	}

	return &member, nil
}

func (r *MemberRepository) Delete(
	ctx context.Context,
	organizationID string,
	identityID string,
) error {
	result, err := r.db.Exec(ctx, `
		DELETE FROM org_members
		WHERE organization_id = $1
			AND identity_id = $2
	`,
		organizationID,
		identityID,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrMemberNotFound
	}

	return nil
}
