package repositories

import (
	"context"

	"backend/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PaymentRepository は orders・order_items とやり取りする
type PaymentRepository interface {
	CreateOrder(ctx context.Context, order *models.Order, items []models.OrderItem) (string, error)
	SetPaymentIntentID(ctx context.Context, orderID, paymentIntentID string) error
}

type paymentRepository struct {
	db *pgxpool.Pool
}

func NewPaymentRepository(db *pgxpool.Pool) PaymentRepository {
	return &paymentRepository{db: db}
}

// CreateOrder は、注文（pending）と明細を1つのトランザクションで作り、注文の id を返す。
// order からは UserID・StoreID・TotalAmount を、items からは ProductID・Quantity・UnitPrice を使う。
// 途中で失敗したら全部取り消すので、明細の無い注文は残らない
func (r *paymentRepository) CreateOrder(ctx context.Context, order *models.Order, items []models.OrderItem) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	// 途中で return したときだけ取り消しになる。Commit のあとに呼ぶと pgx.ErrTxClosed が返るだけで何もしない。
	// 取り消しに失敗しても、接続が閉じれば DB 側で取り消されるので、エラーは明示的に捨てる
	defer func() { _ = tx.Rollback(ctx) }()

	var orderID string
	err = tx.QueryRow(ctx,
		`INSERT INTO public.orders (user_id, store_id, status, total_amount)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		order.UserID, order.StoreID, models.OrderStatusPending, order.TotalAmount,
	).Scan(&orderID)
	if err != nil {
		return "", err
	}

	for _, item := range items {
		_, err := tx.Exec(ctx,
			`INSERT INTO public.order_items (order_id, product_id, quantity, unit_price)
			 VALUES ($1, $2, $3, $4)`,
			orderID, item.ProductID, item.Quantity, item.UnitPrice,
		)
		if err != nil {
			return "", err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return orderID, nil
}

// SetPaymentIntentID は、注文に Stripe の PaymentIntent の id（pi_…）を記録する。
// Webhook で、どの注文の通知かを見分けるのに使う。注文が無ければ ErrNotFound
func (r *paymentRepository) SetPaymentIntentID(ctx context.Context, orderID, paymentIntentID string) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE public.orders
		 SET stripe_payment_intent_id = $2
		 WHERE id = $1`,
		orderID, paymentIntentID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
