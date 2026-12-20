package models

import "time"

// 注文の状態（docs/database.md の「注文の状態」）。変わるのは Webhook のときだけ
const (
	OrderStatusPending  = "pending"
	OrderStatusPaid     = "paid"
	OrderStatusRefunded = "refunded"
	OrderStatusCanceled = "canceled" // 支払われないまま放置された注文（CancelStaleOrders が変える）
)

// Order は orders テーブルの1行（docs/database.md）
type Order struct {
	ID                    string     `json:"id"` // uuid（DB の gen_random_uuid() が作る）
	UserID                string     `json:"user_id"`
	StoreID               int64      `json:"store_id"`
	Status                string     `json:"status"`
	TotalAmount           int        `json:"total_amount"`             // 円。DB の価格で計算した合計
	StripePaymentIntentID *string    `json:"stripe_payment_intent_id"` // PaymentIntent を作るまでは NULL
	CreatedAt             time.Time  `json:"created_at"`
	PaidAt                *time.Time `json:"paid_at"`     // 支払いが確定するまでは NULL
	CanceledAt            *time.Time `json:"canceled_at"` // canceled にした日時。それ以外は NULL
}

// OrderItem は order_items テーブルの1行（docs/database.md）
type OrderItem struct {
	ID        int64  `json:"id"`
	OrderID   string `json:"order_id"`
	StoreID   int64  `json:"store_id"` // 注文と同じ店舗（DB の複合外部キーで、ほかの店の商品は入らない）
	ProductID int64  `json:"product_id"`
	Quantity  int    `json:"quantity"`
	UnitPrice int    `json:"unit_price"` // 買った時点の価格（products.price のコピー）
}
