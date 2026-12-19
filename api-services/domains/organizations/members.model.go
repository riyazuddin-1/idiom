package organizations

type OrgMember struct {
	OrganizationID string `json:"org_id"`
	IdentityID     string `json:"identity_id"`
	Email          string `json:"email,omitempty"`
	DisplayName    string `json:"display_name,omitempty"`
	Role           string `json:"role"`
	Status         string `json:"status"`
	InvitedBy      string `json:"invited_by"`
	JoinedAt       string `json:"joined_at"`
}

type InviteMemberInput struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}
