package request

// ClaimStaffRequest は POST /staff/claim の JSON（docs/api.md）
type ClaimStaffRequest struct {
	InviteCode string `json:"invite_code" binding:"required"`
}
