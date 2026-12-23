package models

import "time"

// ロール（docs/database.md の profiles）。JWT の中の role（"authenticated"）とは別物
const (
	RoleUser  = "user"
	RoleStaff = "staff"
)

// User は profiles テーブルの1行（docs/database.md）
type User struct {
	ID          string    `json:"id"` // uuid。Supabase Auth のユーザー ID と同じ
	DisplayName *string   `json:"display_name"`
	Role        string    `json:"role"`
	StoreID     *int64    `json:"store_id"` // スタッフの店舗。一般ユーザーは NULL
	CreatedAt   time.Time `json:"created_at"`
}
