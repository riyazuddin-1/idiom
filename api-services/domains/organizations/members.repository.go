package organizations

import (
	"context"
	"errors"

	"idiom-api-services/packages/database/postgres"

	"github.com/jackc/pgx/v5"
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
			om.organization_id,
			om.identity_id,
			COALESCE(i.email, ''),
			COALESCE(i.display_name, ''),
			om.role,
			om.status,
			COALESCE(om.invited_by, ''),
			COALESCE(om.joined_at::text, '')
		FROM org_members om
		LEFT JOIN identities i ON i.id = om.identity_id
		WHERE om.organization_id = $1
		ORDER BY om.joined_at DESC NULLS LAST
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
			&member.Email,
			&member.DisplayName,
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
			COALESCE(invited_by, ''),
			COALESCE(joined_at::text, '')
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
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMemberNotFound
		}
		return nil, err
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
			COALESCE(invited_by, ''),
			COALESCE(joined_at::text, '')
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
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrMemberNotFound
		}
		return nil, err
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

func (r *MemberRepository) InviteByEmail(
	ctx context.Context,
	organizationID string,
	projectID string,
	inviterID string,
	email string,
	role string,
) (*OrgMember, error) {
	var identityID string
	var displayName string
	err := r.db.QueryRow(ctx, `
		SELECT id, COALESCE(display_name, '')
		FROM identities
		WHERE project_id = $1
			AND LOWER(email) = LOWER($2)
	`, projectID, email).Scan(&identityID, &displayName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInviteeNotFound
		}
		return nil, err
	}

	var existingStatus string
	err = r.db.QueryRow(ctx, `
		SELECT status
		FROM org_members
		WHERE organization_id = $1
			AND identity_id = $2
	`, organizationID, identityID).Scan(&existingStatus)
	if err == nil {
		switch existingStatus {
		case "active":
			return nil, ErrAlreadyMember
		case "invited":
			return nil, ErrAlreadyInvited
		}
		var member OrgMember
		err = r.db.QueryRow(ctx, `
			UPDATE org_members
			SET role = $3, status = 'invited', invited_by = $4, joined_at = NOW()
			WHERE organization_id = $1 AND identity_id = $2
			RETURNING organization_id, identity_id, role, status, COALESCE(invited_by, ''), COALESCE(joined_at::text, '')
		`, organizationID, identityID, role, inviterID).Scan(
			&member.OrganizationID,
			&member.IdentityID,
			&member.Role,
			&member.Status,
			&member.InvitedBy,
			&member.JoinedAt,
		)
		if err != nil {
			return nil, err
		}
		member.Email = email
		member.DisplayName = displayName
		return &member, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	var member OrgMember
	err = r.db.QueryRow(ctx, `
		INSERT INTO org_members (organization_id, identity_id, role, status, invited_by)
		VALUES ($1, $2, $3, 'invited', $4)
		RETURNING organization_id, identity_id, role, status, COALESCE(invited_by, ''), COALESCE(joined_at::text, '')
	`, organizationID, identityID, role, inviterID).Scan(
		&member.OrganizationID,
		&member.IdentityID,
		&member.Role,
		&member.Status,
		&member.InvitedBy,
		&member.JoinedAt,
	)
	if err != nil {
		return nil, err
	}
	member.Email = email
	member.DisplayName = displayName
	return &member, nil
}

func (r *MemberRepository) AcceptInvitation(
	ctx context.Context,
	organizationID string,
	identityID string,
) (*OrgMember, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE org_members
		SET status = 'active', joined_at = NOW()
		WHERE organization_id = $1
			AND identity_id = $2
			AND status = 'invited'
		RETURNING
			organization_id,
			identity_id,
			role,
			status,
			COALESCE(invited_by, ''),
			COALESCE(joined_at::text, '')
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
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvitationNotFound
		}
		return nil, err
	}
	return &member, nil
}

func (r *MemberRepository) DeclineInvitation(
	ctx context.Context,
	organizationID string,
	identityID string,
) error {
	result, err := r.db.Exec(ctx, `
		DELETE FROM org_members
		WHERE organization_id = $1
			AND identity_id = $2
			AND status = 'invited'
	`, organizationID, identityID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrInvitationNotFound
	}
	return nil
}
