package response

// Me は GET /me で返す形（docs/api.md）。StoreID は、スタッフでなければ null
type Me struct {
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
	StoreID *int64 `json:"store_id"`
}

// ClaimStaff は POST /staff/claim で返す形（docs/api.md）
type ClaimStaff struct {
	Role    string `json:"role"`
	StoreID int64  `json:"store_id"`
}
