package repositories

import (
	"context"
	"errors"
	"time"

	"backend/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PaymentRepository は orders・order_items とやり取りする
type PaymentRepository interface {
	CreateOrder(ctx context.Context, order *models.Order, items []models.OrderItem) (string, error)
	SetPaymentIntentID(ctx context.Context, orderID, paymentIntentID string) error
	FindOrderByIDAndUser(ctx context.Context, orderID, userID string) (*models.Order, error)
	InTx(ctx context.Context, fn func(tx PaymentTx) error) error
	ListStalePendingOrders(ctx context.Context, createdBefore time.Time, limit int) ([]models.Order, error)
	MarkCanceled(ctx context.Context, orderID string) (bool, error)
}

// PaymentTx は、1つのトランザクションの中でする操作（Webhook で支払いを確定するため）。
// 行のロックはトランザクションが終わるまで続く。何をするかの判断は services でする
type PaymentTx interface {
	LockOrderByPaymentIntentID(ctx context.Context, paymentIntentID string) (*models.Order, error)
	LockOrderItemStocks(ctx context.Context, orderID string) ([]OrderItemStock, error)
	DecrementStock(ctx context.Context, productID int64, quantity int) error
	MarkPaid(ctx context.Context, orderID string) error
	MarkRefunded(ctx context.Context, orderID string) error
}

// OrderItemStock は、注文の明細1行と、その商品の今の在庫
type OrderItemStock struct {
	ProductID int64
	Quantity  int // 注文した個数（order_items.quantity）
	Stock     int // 今の在庫（products.quantity）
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
		// store_id は注文と同じ。DB の複合外部キーで、商品も同じ店舗のものしか入らない
		_, err := tx.Exec(ctx,
			`INSERT INTO public.order_items (order_id, store_id, product_id, quantity, unit_price)
			 VALUES ($1, $2, $3, $4, $5)`,
			orderID, order.StoreID, item.ProductID, item.Quantity, item.UnitPrice,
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

// FindOrderByIDAndUser は、userID の人の注文 orderID を1件返す（完了画面が支払いの結果を待つため）。
// 状態を返すのに要る列（id・status・total_amount）だけを読む。
// 注文が無いときも、ほかの人の注文のときも、同じく ErrNotFound（どちらなのかを外に出さない）。
// orderID は UUID の形のものを渡すこと（形がおかしいと Postgres がエラーを返す。形の確認は controller でする）
func (r *paymentRepository) FindOrderByIDAndUser(ctx context.Context, orderID, userID string) (*models.Order, error) {
	o := models.Order{UserID: userID}
	err := r.db.QueryRow(ctx,
		`SELECT id, status, total_amount
		 FROM public.orders
		 WHERE id = $1 AND user_id = $2`,
		orderID, userID,
	).Scan(&o.ID, &o.Status, &o.TotalAmount)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// ListStalePendingOrders は、createdBefore より前に作られて pending のままの注文を、古い順に limit 件まで返す
// （支払われないまま放置された注文を canceled にするため）。id と stripe_payment_intent_id だけを読む
func (r *paymentRepository) ListStalePendingOrders(ctx context.Context, createdBefore time.Time, limit int) ([]models.Order, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, stripe_payment_intent_id
		 FROM public.orders
		 WHERE status = $1 AND created_at < $2
		 ORDER BY created_at
		 LIMIT $3`,
		models.OrderStatusPending, createdBefore, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []models.Order{}
	for rows.Next() {
		o := models.Order{Status: models.OrderStatusPending}
		if err := rows.Scan(&o.ID, &o.StripePaymentIntentID); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return orders, nil
}

// MarkCanceled は、pending の注文を canceled にして、canceled_at に今の時刻を入れる。
// その間に Webhook で paid になっていたら変えずに false を返す（pending のときだけ変える）
func (r *paymentRepository) MarkCanceled(ctx context.Context, orderID string) (bool, error) {
	tag, err := r.db.Exec(ctx,
		`UPDATE public.orders
		 SET status = $2, canceled_at = now()
		 WHERE id = $1 AND status = $3`,
		orderID, models.OrderStatusCanceled, models.OrderStatusPending,
	)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// InTx は fn を1つのトランザクションで実行する。fn が nil を返せば COMMIT し、エラーを返せば取り消す。
// 何も変えずに nil を返しても COMMIT になる（ロックが外れるだけ）
func (r *paymentRepository) InTx(ctx context.Context, fn func(tx PaymentTx) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	// CreateOrder と同じ。Commit のあとに呼んでも何もしない
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(&paymentTx{tx: tx}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type paymentTx struct {
	tx pgx.Tx
}

// LockOrderByPaymentIntentID は、PaymentIntent の id（pi_…）の注文を FOR UPDATE でロックして、id と status を返す。
// 同じ通知が同時に2回届いても、2通目はここでロックが外れるのを待つ。無ければ ErrNotFound
func (t *paymentTx) LockOrderByPaymentIntentID(ctx context.Context, paymentIntentID string) (*models.Order, error) {
	o := models.Order{StripePaymentIntentID: &paymentIntentID}
	err := t.tx.QueryRow(ctx,
		`SELECT id, status
		 FROM public.orders
		 WHERE stripe_payment_intent_id = $1
		 FOR UPDATE`,
		paymentIntentID,
	).Scan(&o.ID, &o.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// LockOrderItemStocks は、注文の明細と、その商品の在庫を返す。商品の行は FOR UPDATE でロックする。
// 商品は id の順にロックして、同時に来たほかの注文とのデッドロックを起こしにくくする
func (t *paymentTx) LockOrderItemStocks(ctx context.Context, orderID string) ([]OrderItemStock, error) {
	rows, err := t.tx.Query(ctx,
		`SELECT oi.product_id, oi.quantity, p.quantity
		 FROM public.order_items oi
		 JOIN public.products p ON p.id = oi.product_id
		 WHERE oi.order_id = $1
		 ORDER BY p.id
		 FOR UPDATE OF p`,
		orderID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []OrderItemStock{}
	for rows.Next() {
		var it OrderItemStock
		if err := rows.Scan(&it.ProductID, &it.Quantity, &it.Stock); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// DecrementStock は、商品の在庫を quantity だけ減らす。商品が無ければ ErrNotFound
func (t *paymentTx) DecrementStock(ctx context.Context, productID int64, quantity int) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE public.products
		 SET quantity = quantity - $2
		 WHERE id = $1`,
		productID, quantity,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// MarkPaid は、注文を paid にして、paid_at に今の時刻を入れる。注文が無ければ ErrNotFound
func (t *paymentTx) MarkPaid(ctx context.Context, orderID string) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE public.orders
		 SET status = $2, paid_at = now()
		 WHERE id = $1`,
		orderID, models.OrderStatusPaid,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// MarkRefunded は、注文を refunded にする（在庫が足りず返金したとき）。注文が無ければ ErrNotFound
func (t *paymentTx) MarkRefunded(ctx context.Context, orderID string) error {
	tag, err := t.tx.Exec(ctx,
		`UPDATE public.orders
		 SET status = $2
		 WHERE id = $1`,
		orderID, models.OrderStatusRefunded,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
