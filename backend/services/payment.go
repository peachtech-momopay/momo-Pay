package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"backend/dto/request"
	"backend/dto/response"
	"backend/models"
	"backend/repositories"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)

// minChargeAmount は Stripe で決済できる最低額（円）。orders.total_amount の CHECK (>= 50) と同じ
const minChargeAmount = 50

// ErrDuplicateProduct は、同じ product_id が items に2回以上あること。controller はこれを 400 にする。
// そのまま進むと order_items の UNIQUE (order_id, product_id) にぶつかるので、先に弾く
var ErrDuplicateProduct = errors.New("duplicate product_id")

// ErrBelowMinimumAmount は、合計が50円未満で Stripe で決済できないこと。controller はこれを 400 にする
var ErrBelowMinimumAmount = errors.New("total amount must be at least 50 yen")

// ErrPaymentProvider は、Stripe に PaymentIntent を作ってもらえなかったこと。controller はこれを 502 にする
var ErrPaymentProvider = errors.New("payment provider error")

// ErrOrderNotFound は、呼んだ人の注文の中にその id が無いこと（存在しない注文・ほかの人の注文）。controller はこれを 404 にする
var ErrOrderNotFound = errors.New("order not found")

// ErrInvalidSignature は、Webhook の署名を確かめられなかったこと（偽物・壊れた通知）。controller はこれを 400 にする
var ErrInvalidSignature = errors.New("invalid signature")

// OutOfStockError は、在庫が足りない商品があること。controller はこれを 409 にして、ProductID も返す
type OutOfStockError struct {
	ProductID int64
}

func (e *OutOfStockError) Error() string { return "out of stock" }

type PaymentService interface {
	Checkout(ctx context.Context, userID string, req request.CheckoutRequest) (*response.Checkout, error)
	GetOrder(ctx context.Context, userID, orderID string) (*response.Order, error)
	HandleStripeWebhook(ctx context.Context, payload []byte, signature string) error
	CancelStaleOrders(ctx context.Context, olderThan time.Duration) (int, error)
}

// staleOrderBatchSize は、CancelStaleOrders が1回で見る注文の数の上限（Stripe を呼びすぎないため）
const staleOrderBatchSize = 50

type paymentService struct {
	productRepo   repositories.ProductRepository
	paymentRepo   repositories.PaymentRepository
	gateway       PaymentGateway
	webhookSecret string // Webhook の署名を確かめる鍵（whsec_…）
}

func NewPaymentService(productRepo repositories.ProductRepository, paymentRepo repositories.PaymentRepository, gateway PaymentGateway, webhookSecret string) PaymentService {
	return &paymentService{productRepo: productRepo, paymentRepo: paymentRepo, gateway: gateway, webhookSecret: webhookSecret}
}

// Checkout は「購入へ進む」の処理。注文（pending）と明細を作り、Stripe に PaymentIntent を作ってもらう。
// この時点ではお金も在庫も動かない（動くのは Webhook のときだけ）。
// req は controller で binding を通したもの（items は1件以上、quantity は1以上）を受け取る。
//
// エラー：同じ商品が2回 → ErrDuplicateProduct、無い・ほかの店の商品 → ErrProductNotFound、
// 在庫不足 → *OutOfStockError、50円未満 → ErrBelowMinimumAmount、Stripe の失敗 → ErrPaymentProvider
func (s *paymentService) Checkout(ctx context.Context, userID string, req request.CheckoutRequest) (*response.Checkout, error) {
	// 1. 同じ商品が2回来ていないか
	ids := make([]int64, 0, len(req.Items))
	seen := make(map[int64]bool, len(req.Items))
	for _, item := range req.Items {
		if seen[item.ProductID] {
			return nil, ErrDuplicateProduct
		}
		seen[item.ProductID] = true
		ids = append(ids, item.ProductID)
	}

	// 2. DB から価格と在庫を読む。件数が合わなければ、無い商品かほかの店の商品が混じっている
	products, err := s.productRepo.ListByStoreAndIDs(ctx, req.StoreID, ids)
	if err != nil {
		return nil, err
	}
	if len(products) != len(ids) {
		return nil, ErrProductNotFound
	}
	byID := make(map[int64]models.Product, len(products))
	for _, p := range products {
		byID[p.ID] = p
	}

	// 3. 在庫を確かめながら、DB の価格で合計を計算する（フロントの金額は使わない）
	total := 0
	items := make([]models.OrderItem, 0, len(req.Items))
	for _, item := range req.Items {
		p := byID[item.ProductID]
		if p.Quantity < item.Quantity {
			return nil, &OutOfStockError{ProductID: item.ProductID}
		}
		total += p.Price * item.Quantity
		items = append(items, models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: p.Price, // 買った時点の価格を残す
		})
	}
	if total < minChargeAmount {
		return nil, ErrBelowMinimumAmount
	}

	// 4. 注文（pending）と明細を作る
	orderID, err := s.paymentRepo.CreateOrder(ctx, &models.Order{
		UserID:      userID,
		StoreID:     req.StoreID,
		TotalAmount: total,
	}, items)
	if err != nil {
		return nil, err
	}

	// 5. Stripe に PaymentIntent を作ってもらう。
	// 失敗しても作った pending の注文は消さない（お金も在庫も動いていないので害はない）
	pi, err := s.gateway.CreatePaymentIntent(ctx, orderID, total)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrPaymentProvider, err)
	}

	// 6. どの注文の PaymentIntent かを記録する（Webhook で注文を見分けるため）
	if err := s.paymentRepo.SetPaymentIntentID(ctx, orderID, pi.ID); err != nil {
		return nil, err
	}

	return &response.Checkout{
		OrderID:      orderID,
		ClientSecret: pi.ClientSecret,
		TotalAmount:  total,
	}, nil
}

// GetOrder は、userID の人の注文 orderID の状態と合計を返す。完了画面が Webhook の処理を待つのに使う。
// orderID は controller で UUID の形だと確かめたものを受け取る。
//
// エラー：存在しない注文・ほかの人の注文 → ErrOrderNotFound（どちらも同じにして、注文があることを教えない）
func (s *paymentService) GetOrder(ctx context.Context, userID, orderID string) (*response.Order, error) {
	order, err := s.paymentRepo.FindOrderByIDAndUser(ctx, orderID, userID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	return &response.Order{
		OrderID:     order.ID,
		Status:      order.Status,
		TotalAmount: order.TotalAmount,
	}, nil
}

// HandleStripeWebhook は、Stripe からの通知（Webhook）を処理する。payload は生のリクエストボディ、
// signature は Stripe-Signature ヘッダー。処理するのは payment_intent.succeeded だけで、
// それ以外（payment_failed など）は何もせず nil を返す。
//
// エラー：署名が違う → ErrInvalidSignature。DB の失敗はそのまま返す（controller が 500 にして、Stripe が送り直す）。
// 返金の失敗も同じ。知らない注文・2回目の通知・在庫不足（返金できたとき）はエラーにしない（送り直してもらっても結果は変わらないため）
func (s *paymentService) HandleStripeWebhook(ctx context.Context, payload []byte, signature string) error {
	// 1. 署名を確かめる。偽物の通知で在庫を減らされないように、ほかの何よりも先にする
	event, err := webhook.ConstructEvent(payload, signature, s.webhookSecret)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSignature, err)
	}

	// 2. 支払い成功の通知だけを処理する
	if event.Type != stripe.EventTypePaymentIntentSucceeded {
		return nil
	}
	var pi stripe.PaymentIntent
	if err := json.Unmarshal(event.Data.Raw, &pi); err != nil {
		return fmt.Errorf("parse payment_intent: %w", err)
	}

	// 3. 在庫を減らして paid にする（足りなければ返金して refunded にする）
	return s.confirmPayment(ctx, pi.ID)
}

// confirmPayment は、PaymentIntent の注文の在庫を減らして paid にする。全部を1つのトランザクションでする。
// 先に注文の行をロックするので、同じ通知が同時に2回届いても、2通目は paid を見て止まる（在庫は1回分しか減らない）。
// 在庫が足りなければ在庫は減らさず、Stripe で返金して refunded にする。
// 返金に失敗したらエラーを返して取り消す（controller が 500 にして、Stripe が送り直す）
func (s *paymentService) confirmPayment(ctx context.Context, paymentIntentID string) error {
	return s.paymentRepo.InTx(ctx, func(tx repositories.PaymentTx) error {
		// 1. 注文の行をロックする。pending でなければ、もう処理した通知なので何もしない
		order, err := tx.LockOrderByPaymentIntentID(ctx, paymentIntentID)
		if errors.Is(err, repositories.ErrNotFound) {
			// stripe trigger で作った通知など。送り直してもらっても見つからないので nil
			log.Printf("webhook: PaymentIntent %s の注文が無いので何もしない", paymentIntentID)
			return nil
		}
		if err != nil {
			return err
		}
		if order.Status != models.OrderStatusPending {
			return nil
		}

		// 2. 明細の商品の在庫をロックして読み、全部足りるかを確かめる
		items, err := tx.LockOrderItemStocks(ctx, order.ID)
		if err != nil {
			return err
		}
		for _, it := range items {
			if it.Stock < it.Quantity {
				log.Printf("webhook: 在庫不足のため注文 %s を返金する（product_id=%d 在庫%d < 注文%d）",
					order.ID, it.ProductID, it.Stock, it.Quantity)
				if err := s.gateway.Refund(ctx, order.ID, paymentIntentID); err != nil {
					return fmt.Errorf("refund order %s: %w", order.ID, err)
				}
				return tx.MarkRefunded(ctx, order.ID)
			}
		}

		// 3. 在庫を減らして paid にする
		for _, it := range items {
			if err := tx.DecrementStock(ctx, it.ProductID, it.Quantity); err != nil {
				return err
			}
		}
		return tx.MarkPaid(ctx, order.ID)
	})
}

// CancelStaleOrders は、作ってから olderThan より長く pending のままの注文を canceled にし、canceled にした数を返す。
// 「購入へ進む」のあと支払わずに離れた注文が、pending のまま溜まらないようにする（main.go が定期的に呼ぶ）。
//   - PaymentIntent がある注文は、先に Stripe で取り消す。払われている途中・払われた後なら取り消さず pending のまま
//     （支払い済みなのに Webhook がまだ届いていない・返金に失敗し続けている注文もここ）
//   - PaymentIntent が無い注文（Stripe で作れなかった）は、そのまま canceled にする
//   - 1件が失敗してもログを出して次へ進む。DB から一覧を読めないときだけエラーを返す
func (s *paymentService) CancelStaleOrders(ctx context.Context, olderThan time.Duration) (int, error) {
	orders, err := s.paymentRepo.ListStalePendingOrders(ctx, time.Now().Add(-olderThan), staleOrderBatchSize)
	if err != nil {
		return 0, err
	}
	canceled := 0
	for _, o := range orders {
		if o.StripePaymentIntentID != nil {
			ok, err := s.gateway.CancelAbandonedPaymentIntent(ctx, *o.StripePaymentIntentID)
			if err != nil {
				log.Printf("cancel stale order: 注文 %s の PaymentIntent を取り消せない: %v", o.ID, err)
				continue
			}
			if !ok {
				continue
			}
		}
		changed, err := s.paymentRepo.MarkCanceled(ctx, o.ID)
		if err != nil {
			log.Printf("cancel stale order: 注文 %s を canceled にできない: %v", o.ID, err)
			continue
		}
		if changed {
			canceled++
		}
	}
	return canceled, nil
}
