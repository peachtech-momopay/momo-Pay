package models

import "time"

// Product は products テーブルの1行（docs/database.md）
type Product struct {
	ID        int64     `json:"id"`
	StoreID   int64     `json:"store_id"`
	Barcode   string    `json:"barcode"`
	Name      string    `json:"name"`
	Price     int       `json:"price"`    // 税込・円
	Quantity  int       `json:"quantity"` // 在庫数
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
