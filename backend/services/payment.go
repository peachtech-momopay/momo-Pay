package services

import (
	"context"
	"errors"
	"fmt"

	"backend/dto/request"
	"backend/dto/response"
	"backend/models"
	"backend/repositories"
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

// OutOfStockError は、在庫が足りない商品があること。controller はこれを 409 にして、ProductID も返す
type OutOfStockError struct {
	ProductID int64
}

func (e *OutOfStockError) Error() string { return "out of stock" }

type PaymentService interface {
	Checkout(ctx context.Context, userID string, req request.CheckoutRequest) (*response.Checkout, error)
}

type paymentService struct {
	productRepo repositories.ProductRepository
	paymentRepo repositories.PaymentRepository
	gateway     PaymentGateway
}

func NewPaymentService(productRepo repositories.ProductRepository, paymentRepo repositories.PaymentRepository, gateway PaymentGateway) PaymentService {
	return &paymentService{productRepo: productRepo, paymentRepo: paymentRepo, gateway: gateway}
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
