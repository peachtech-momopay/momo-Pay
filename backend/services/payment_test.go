package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"backend/dto/request"
	"backend/dto/response"
	"backend/models"
	"backend/repositories"

	"github.com/stripe/stripe-go/v87"
	"github.com/stripe/stripe-go/v87/webhook"
)

// fakePaymentRepo は orders・order_items の DB の代わり。決めた値を返し、受け取った引数を覚える
type fakePaymentRepo struct {
	orderID   string
	createErr error
	setErr    error

	createCalled bool
	gotOrder     *models.Order
	gotItems     []models.OrderItem
	setCalled    bool
	gotSetID     string
	gotPIID      string

	tx        *fakePaymentTx // InTx で fn に渡す。Checkout のテストでは nil（InTx は使わない）
	inTxCalls int

	order        *models.Order // FindOrderByIDAndUser で返す
	findErr      error
	gotFindOrder string
	gotFindUser  string

	staleOrders      []models.Order // ListStalePendingOrders で返す
	staleErr         error
	gotStaleBefore   time.Time
	cancelChanged    map[string]bool  // MarkCanceled で返す。無い id は true
	cancelErr        map[string]error // MarkCanceled で返すエラー
	gotCanceledOrder []string
}

func (f *fakePaymentRepo) CreateOrder(_ context.Context, order *models.Order, items []models.OrderItem) (string, error) {
	f.createCalled = true
	f.gotOrder = order
	f.gotItems = items
	return f.orderID, f.createErr
}

func (f *fakePaymentRepo) SetPaymentIntentID(_ context.Context, orderID, paymentIntentID string) error {
	f.setCalled = true
	f.gotSetID = orderID
	f.gotPIID = paymentIntentID
	return f.setErr
}

func (f *fakePaymentRepo) FindOrderByIDAndUser(_ context.Context, orderID, userID string) (*models.Order, error) {
	f.gotFindOrder = orderID
	f.gotFindUser = userID
	return f.order, f.findErr
}

func (f *fakePaymentRepo) ListStalePendingOrders(_ context.Context, createdBefore time.Time, _ int) ([]models.Order, error) {
	f.gotStaleBefore = createdBefore
	return f.staleOrders, f.staleErr
}

func (f *fakePaymentRepo) MarkCanceled(_ context.Context, orderID string) (bool, error) {
	f.gotCanceledOrder = append(f.gotCanceledOrder, orderID)
	if err := f.cancelErr[orderID]; err != nil {
		return false, err
	}
	if changed, ok := f.cancelChanged[orderID]; ok {
		return changed, nil
	}
	return true, nil
}

// InTx は fn に tx を渡すだけ。エラーのときの取り消しはしない（テストではエラーが返ることだけを見る）
func (f *fakePaymentRepo) InTx(_ context.Context, fn func(repositories.PaymentTx) error) error {
	f.inTxCalls++
	if f.tx == nil {
		return errors.New("InTx is not faked")
	}
	return fn(f.tx)
}

// fakeGateway は Stripe の代わり。決めた PaymentIntent を返し、受け取った引数を覚える
type fakeGateway struct {
	pi  *CreatedPaymentIntent
	err error

	called     bool
	gotOrderID string
	gotAmount  int

	cancelResult map[string]bool  // CancelAbandonedPaymentIntent で返す。無い id は true
	cancelErr    map[string]error // CancelAbandonedPaymentIntent で返すエラー
	gotCancelPI  []string

	refundErr error    // Refund で返すエラー
	gotRefund []string // Refund に渡された「注文 ID/PaymentIntent の ID」
}

func (f *fakeGateway) Refund(_ context.Context, orderID, paymentIntentID string) error {
	f.gotRefund = append(f.gotRefund, orderID+"/"+paymentIntentID)
	return f.refundErr
}

func (f *fakeGateway) CancelAbandonedPaymentIntent(_ context.Context, paymentIntentID string) (bool, error) {
	f.gotCancelPI = append(f.gotCancelPI, paymentIntentID)
	if err := f.cancelErr[paymentIntentID]; err != nil {
		return false, err
	}
	if ok, found := f.cancelResult[paymentIntentID]; found {
		return ok, nil
	}
	return true, nil
}

func (f *fakeGateway) CreatePaymentIntent(_ context.Context, orderID string, amount int) (*CreatedPaymentIntent, error) {
	f.called = true
	f.gotOrderID = orderID
	f.gotAmount = amount
	return f.pi, f.err
}

const testUserID = "00000000-0000-0000-0000-00000000d001"

// 店舗1の商品：お茶150円（在庫20）・パン200円（在庫1）・チョコ30円（在庫50）
func checkoutProducts() []models.Product {
	return []models.Product{
		{ID: 1, StoreID: 1, Price: 150, Quantity: 20},
		{ID: 4, StoreID: 1, Price: 200, Quantity: 1},
		{ID: 3, StoreID: 1, Price: 30, Quantity: 50},
	}
}

func newCheckoutFakes() (*fakeProductRepo, *fakePaymentRepo, *fakeGateway) {
	return &fakeProductRepo{products: checkoutProducts()},
		&fakePaymentRepo{orderID: "order-1"},
		&fakeGateway{pi: &CreatedPaymentIntent{ID: "pi_123", ClientSecret: "pi_123_secret_abc"}}
}

func checkoutReq(items ...request.CheckoutItem) request.CheckoutRequest {
	return request.CheckoutRequest{StoreID: 1, Items: items}
}

// お茶150円×2＋パン200円×1（在庫ちょうど）＝500円。注文・明細・PaymentIntent が作られ、client_secret が返ること
func TestCheckout_Success(t *testing.T) {
	productRepo, paymentRepo, gateway := newCheckoutFakes()

	// DB から返る順番とリクエストの順番が違っても、リクエストの順に明細ができること
	got, err := NewPaymentService(productRepo, paymentRepo, gateway, testWebhookSecret).Checkout(context.Background(), testUserID,
		checkoutReq(request.CheckoutItem{ProductID: 4, Quantity: 1}, request.CheckoutItem{ProductID: 1, Quantity: 2}))
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}

	if got.OrderID != "order-1" || got.ClientSecret != "pi_123_secret_abc" || got.TotalAmount != 500 {
		t.Errorf("got = %+v, want order-1 / pi_123_secret_abc / 500", got)
	}
	if productRepo.gotStoreID != 1 {
		t.Errorf("商品を読んだ店舗 = %d, want 1", productRepo.gotStoreID)
	}

	// 注文は呼んだ人・リクエストの店舗・DB の価格で計算した合計で作る
	wantOrder := &models.Order{UserID: testUserID, StoreID: 1, TotalAmount: 500}
	if !reflect.DeepEqual(paymentRepo.gotOrder, wantOrder) {
		t.Errorf("CreateOrder の注文 = %+v, want %+v", paymentRepo.gotOrder, wantOrder)
	}
	// unit_price には DB の今の価格が入る
	wantItems := []models.OrderItem{
		{ProductID: 4, Quantity: 1, UnitPrice: 200},
		{ProductID: 1, Quantity: 2, UnitPrice: 150},
	}
	if !reflect.DeepEqual(paymentRepo.gotItems, wantItems) {
		t.Errorf("CreateOrder の明細 = %+v, want %+v", paymentRepo.gotItems, wantItems)
	}

	if gateway.gotOrderID != "order-1" || gateway.gotAmount != 500 {
		t.Errorf("PaymentIntent に渡した値 = (%q, %d), want (order-1, 500)", gateway.gotOrderID, gateway.gotAmount)
	}
	if paymentRepo.gotSetID != "order-1" || paymentRepo.gotPIID != "pi_123" {
		t.Errorf("SetPaymentIntentID = (%q, %q), want (order-1, pi_123)", paymentRepo.gotSetID, paymentRepo.gotPIID)
	}
}

// 注文を作る前に弾くエラー。どれも注文も PaymentIntent も作らないこと
func TestCheckout_RejectedBeforeOrder(t *testing.T) {
	tests := []struct {
		name    string
		items   []request.CheckoutItem
		wantErr error
	}{
		{
			name:    "同じ product_id が2回",
			items:   []request.CheckoutItem{{ProductID: 1, Quantity: 1}, {ProductID: 1, Quantity: 2}},
			wantErr: ErrDuplicateProduct,
		},
		{
			name:    "無い商品・ほかの店の商品が混じっている（DB から返る件数が足りない）",
			items:   []request.CheckoutItem{{ProductID: 1, Quantity: 1}, {ProductID: 999, Quantity: 1}},
			wantErr: ErrProductNotFound,
		},
		{
			name:    "合計が50円未満（チョコ30円×1）",
			items:   []request.CheckoutItem{{ProductID: 3, Quantity: 1}},
			wantErr: ErrBelowMinimumAmount,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			productRepo, paymentRepo, gateway := newCheckoutFakes()
			_, err := NewPaymentService(productRepo, paymentRepo, gateway, testWebhookSecret).Checkout(context.Background(), testUserID, checkoutReq(tt.items...))
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if paymentRepo.createCalled || gateway.called {
				t.Errorf("注文か PaymentIntent が作られた（CreateOrder=%v, PaymentIntent=%v）", paymentRepo.createCalled, gateway.called)
			}
		})
	}
}

// 合計がちょうど50円なら通ること（25円×2。50円未満だけを弾く境目を確かめる）
func TestCheckout_MinimumAmountBoundary(t *testing.T) {
	productRepo, paymentRepo, gateway := newCheckoutFakes()
	productRepo.products = []models.Product{{ID: 7, StoreID: 1, Price: 25, Quantity: 10}}

	got, err := NewPaymentService(productRepo, paymentRepo, gateway, testWebhookSecret).Checkout(context.Background(), testUserID,
		checkoutReq(request.CheckoutItem{ProductID: 7, Quantity: 2}))
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if got.TotalAmount != 50 {
		t.Errorf("TotalAmount = %d, want 50", got.TotalAmount)
	}
}

// 在庫が足りないときは、どの商品かを持った OutOfStockError を返すこと
func TestCheckout_OutOfStock(t *testing.T) {
	productRepo, paymentRepo, gateway := newCheckoutFakes()

	_, err := NewPaymentService(productRepo, paymentRepo, gateway, testWebhookSecret).Checkout(context.Background(), testUserID,
		checkoutReq(request.CheckoutItem{ProductID: 1, Quantity: 1}, request.CheckoutItem{ProductID: 4, Quantity: 2}))

	var oos *OutOfStockError
	if !errors.As(err, &oos) {
		t.Fatalf("err = %v, want *OutOfStockError", err)
	}
	if oos.ProductID != 4 {
		t.Errorf("ProductID = %d, want 4", oos.ProductID)
	}
	if paymentRepo.createCalled || gateway.called {
		t.Errorf("注文か PaymentIntent が作られた")
	}
}

// Stripe に失敗したら ErrPaymentProvider を返し、PaymentIntent の id は記録しないこと
func TestCheckout_PaymentProviderError(t *testing.T) {
	productRepo, paymentRepo, gateway := newCheckoutFakes()
	gateway.pi = nil
	gateway.err = errors.New("stripe is down")

	_, err := NewPaymentService(productRepo, paymentRepo, gateway, testWebhookSecret).Checkout(context.Background(), testUserID,
		checkoutReq(request.CheckoutItem{ProductID: 1, Quantity: 1}))
	if !errors.Is(err, ErrPaymentProvider) {
		t.Errorf("err = %v, want ErrPaymentProvider", err)
	}
	if paymentRepo.setCalled {
		t.Errorf("SetPaymentIntentID が呼ばれた")
	}
}

// DB のエラーは、そのまま返すこと（controller で 500 になる）
func TestCheckout_DBErrors(t *testing.T) {
	dbErr := errors.New("connection refused")

	t.Run("商品の読み取りに失敗", func(t *testing.T) {
		productRepo, paymentRepo, gateway := newCheckoutFakes()
		productRepo.err = dbErr
		_, err := NewPaymentService(productRepo, paymentRepo, gateway, testWebhookSecret).Checkout(context.Background(), testUserID,
			checkoutReq(request.CheckoutItem{ProductID: 1, Quantity: 1}))
		if !errors.Is(err, dbErr) {
			t.Errorf("err = %v, want %v", err, dbErr)
		}
	})

	t.Run("注文の作成に失敗したら Stripe は呼ばない", func(t *testing.T) {
		productRepo, paymentRepo, gateway := newCheckoutFakes()
		paymentRepo.createErr = dbErr
		_, err := NewPaymentService(productRepo, paymentRepo, gateway, testWebhookSecret).Checkout(context.Background(), testUserID,
			checkoutReq(request.CheckoutItem{ProductID: 1, Quantity: 1}))
		if !errors.Is(err, dbErr) {
			t.Errorf("err = %v, want %v", err, dbErr)
		}
		if gateway.called {
			t.Errorf("Stripe が呼ばれた")
		}
	})

	t.Run("PaymentIntent の id の記録に失敗", func(t *testing.T) {
		productRepo, paymentRepo, gateway := newCheckoutFakes()
		paymentRepo.setErr = dbErr
		_, err := NewPaymentService(productRepo, paymentRepo, gateway, testWebhookSecret).Checkout(context.Background(), testUserID,
			checkoutReq(request.CheckoutItem{ProductID: 1, Quantity: 1}))
		if !errors.Is(err, dbErr) {
			t.Errorf("err = %v, want %v", err, dbErr)
		}
	})
}

// ---- GET /orders/{id} ----

const testOrderID = "3f2a0000-0000-0000-0000-000000000001"

// 本人の注文なら、status と合計を返すこと。repository には URL の id と呼んだ人を渡す
func TestGetOrder_Success(t *testing.T) {
	for _, status := range []string{models.OrderStatusPending, models.OrderStatusPaid, models.OrderStatusRefunded} {
		t.Run(status, func(t *testing.T) {
			repo := &fakePaymentRepo{order: &models.Order{ID: testOrderID, UserID: testUserID, Status: status, TotalAmount: 500}}
			got, err := NewPaymentService(&fakeProductRepo{}, repo, &fakeGateway{}, testWebhookSecret).GetOrder(context.Background(), testUserID, testOrderID)
			if err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			want := &response.Order{OrderID: testOrderID, Status: status, TotalAmount: 500}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got = %+v, want %+v", got, want)
			}
			if repo.gotFindOrder != testOrderID || repo.gotFindUser != testUserID {
				t.Errorf("FindOrderByIDAndUser(%q, %q), want (%q, %q)", repo.gotFindOrder, repo.gotFindUser, testOrderID, testUserID)
			}
		})
	}
}

// 存在しない注文・ほかの人の注文（どちらも repository では ErrNotFound）は ErrOrderNotFound にすること
func TestGetOrder_NotFound(t *testing.T) {
	repo := &fakePaymentRepo{findErr: repositories.ErrNotFound}
	got, err := NewPaymentService(&fakeProductRepo{}, repo, &fakeGateway{}, testWebhookSecret).GetOrder(context.Background(), testUserID, testOrderID)
	if !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("err = %v, want %v", err, ErrOrderNotFound)
	}
	if got != nil {
		t.Errorf("got = %+v, want nil", got)
	}
}

// DB のエラーは、ErrOrderNotFound にせずそのまま返すこと（controller で 500 になる）
func TestGetOrder_DBError(t *testing.T) {
	dbErr := errors.New("connection refused")
	repo := &fakePaymentRepo{findErr: dbErr}
	_, err := NewPaymentService(&fakeProductRepo{}, repo, &fakeGateway{}, testWebhookSecret).GetOrder(context.Background(), testUserID, testOrderID)
	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want %v", err, dbErr)
	}
}

// ---- Webhook ----

const testWebhookSecret = "whsec_test_secret"

// fakePaymentTx はトランザクションの中の DB の代わり。注文1件と在庫を持ち、呼ばれると中身を書き換える。
// 状態を持つので、同じ通知を2回送ったときに2回目が paid を見て止まるかも試せる
type fakePaymentTx struct {
	order   *models.Order      // nil なら注文が無い
	items   []models.OrderItem // 注文の明細
	stocks  map[int64]int      // product_id → 在庫
	lockErr error              // LockOrderByPaymentIntentID が返すエラー
	decErr  error              // DecrementStock が返すエラー

	refundedErr error // MarkRefunded が返すエラー

	gotPIID        string
	decrementCalls int
}

func (f *fakePaymentTx) LockOrderByPaymentIntentID(_ context.Context, paymentIntentID string) (*models.Order, error) {
	f.gotPIID = paymentIntentID
	if f.lockErr != nil {
		return nil, f.lockErr
	}
	if f.order == nil || *f.order.StripePaymentIntentID != paymentIntentID {
		return nil, repositories.ErrNotFound
	}
	o := *f.order
	return &o, nil
}

func (f *fakePaymentTx) LockOrderItemStocks(context.Context, string) ([]repositories.OrderItemStock, error) {
	items := []repositories.OrderItemStock{}
	for _, it := range f.items {
		items = append(items, repositories.OrderItemStock{ProductID: it.ProductID, Quantity: it.Quantity, Stock: f.stocks[it.ProductID]})
	}
	return items, nil
}

func (f *fakePaymentTx) DecrementStock(_ context.Context, productID int64, quantity int) error {
	f.decrementCalls++
	if f.decErr != nil {
		return f.decErr
	}
	f.stocks[productID] -= quantity
	return nil
}

func (f *fakePaymentTx) MarkPaid(context.Context, string) error {
	f.order.Status = models.OrderStatusPaid
	return nil
}

func (f *fakePaymentTx) MarkRefunded(context.Context, string) error {
	if f.refundedErr != nil {
		return f.refundedErr
	}
	f.order.Status = models.OrderStatusRefunded
	return nil
}

// newWebhookFakes は、pi_123 の pending の注文（お茶×2・パン×1）と在庫（お茶20・パン1）を用意する
func newWebhookFakes() (*fakePaymentRepo, *fakePaymentTx) {
	tx := &fakePaymentTx{
		order: &models.Order{ID: "order-1", Status: models.OrderStatusPending, StripePaymentIntentID: strPtr("pi_123")},
		items: []models.OrderItem{
			{ProductID: 1, Quantity: 2},
			{ProductID: 4, Quantity: 1},
		},
		stocks: map[int64]int{1: 20, 4: 1},
	}
	return &fakePaymentRepo{tx: tx}, tx
}

func newWebhookService(repo *fakePaymentRepo) PaymentService {
	return newWebhookServiceWith(repo, &fakeGateway{})
}

func newWebhookServiceWith(repo *fakePaymentRepo, gateway PaymentGateway) PaymentService {
	return NewPaymentService(&fakeProductRepo{}, repo, gateway, testWebhookSecret)
}

// signedEvent は、Stripe が送ってくる形の通知を作り、secret で署名した Stripe-Signature ヘッダーと一緒に返す
func signedEvent(t *testing.T, eventType, paymentIntentID, secret string) ([]byte, string) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"id":          "evt_1",
		"object":      "event",
		"api_version": stripe.APIVersion,
		"type":        eventType,
		"data": map[string]any{
			"object": map[string]any{"id": paymentIntentID, "object": "payment_intent"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	signed := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{Payload: payload, Secret: secret})
	return payload, signed.Header
}

// 署名が違う・無い・ボディを書き換えた通知は ErrInvalidSignature になり、DB には触らない
func TestHandleStripeWebhook_InvalidSignature(t *testing.T) {
	payload, header := signedEvent(t, "payment_intent.succeeded", "pi_123", testWebhookSecret)
	_, otherHeader := signedEvent(t, "payment_intent.succeeded", "pi_123", "whsec_other")
	tampered := bytes.Replace(payload, []byte("pi_123"), []byte("pi_999"), 1)

	tests := []struct {
		name    string
		payload []byte
		header  string
	}{
		{"ほかの鍵で署名されている", payload, otherHeader},
		{"Stripe-Signature が無い", payload, ""},
		{"署名のあとでボディが書き換えられた", tampered, header},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, _ := newWebhookFakes()
			err := newWebhookService(repo).HandleStripeWebhook(context.Background(), tt.payload, tt.header)
			if !errors.Is(err, ErrInvalidSignature) {
				t.Errorf("err = %v, want ErrInvalidSignature", err)
			}
			if repo.inTxCalls != 0 {
				t.Error("署名が違うのに DB を触った")
			}
		})
	}
}

// payment_intent.succeeded 以外（カード拒否など）は何もしない
func TestHandleStripeWebhook_IgnoresOtherEvents(t *testing.T) {
	for _, eventType := range []string{"payment_intent.payment_failed", "payment_intent.created", "charge.succeeded"} {
		t.Run(eventType, func(t *testing.T) {
			repo, _ := newWebhookFakes()
			payload, header := signedEvent(t, eventType, "pi_123", testWebhookSecret)
			if err := newWebhookService(repo).HandleStripeWebhook(context.Background(), payload, header); err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if repo.inTxCalls != 0 {
				t.Error("支払い成功以外の通知で DB を触った")
			}
		})
	}
}

// 支払い成功で、在庫が注文の数だけ減り（パンは在庫ちょうど）、注文が paid になる
func TestHandleStripeWebhook_Succeeded(t *testing.T) {
	repo, tx := newWebhookFakes()
	payload, header := signedEvent(t, "payment_intent.succeeded", "pi_123", testWebhookSecret)

	if err := newWebhookService(repo).HandleStripeWebhook(context.Background(), payload, header); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if tx.gotPIID != "pi_123" {
		t.Errorf("注文を探した PaymentIntent = %q, want pi_123", tx.gotPIID)
	}
	if want := map[int64]int{1: 18, 4: 0}; !reflect.DeepEqual(tx.stocks, want) {
		t.Errorf("stocks = %v, want %v", tx.stocks, want)
	}
	if tx.order.Status != models.OrderStatusPaid {
		t.Errorf("status = %q, want paid", tx.order.Status)
	}
}

// 同じ通知を2回送っても、2回目は paid を見て止まるので、在庫は1回分しか減らない
func TestHandleStripeWebhook_SameEventTwice(t *testing.T) {
	repo, tx := newWebhookFakes()
	svc := newWebhookService(repo)
	payload, header := signedEvent(t, "payment_intent.succeeded", "pi_123", testWebhookSecret)

	for i := 0; i < 2; i++ {
		if err := svc.HandleStripeWebhook(context.Background(), payload, header); err != nil {
			t.Fatalf("%d回目: err = %v, want nil", i+1, err)
		}
	}
	if want := map[int64]int{1: 18, 4: 0}; !reflect.DeepEqual(tx.stocks, want) {
		t.Errorf("stocks = %v, want %v（1回分だけ減る）", tx.stocks, want)
	}
	if tx.decrementCalls != 2 {
		t.Errorf("DecrementStock の回数 = %d, want 2（商品2つを1回ずつ）", tx.decrementCalls)
	}
}

// 在庫が足りない商品が1つでもあれば、どの在庫も減らさず、返金して refunded にする。
// 同じ通知がもう一度届いても、refunded を見て止まるので、返金は1回だけ
func TestHandleStripeWebhook_OutOfStock(t *testing.T) {
	repo, tx := newWebhookFakes()
	tx.stocks[4] = 0 // 注文を作ったあとでパンが売り切れた
	gateway := &fakeGateway{}
	svc := newWebhookServiceWith(repo, gateway)
	payload, header := signedEvent(t, "payment_intent.succeeded", "pi_123", testWebhookSecret)

	for i := 0; i < 2; i++ {
		if err := svc.HandleStripeWebhook(context.Background(), payload, header); err != nil {
			t.Fatalf("%d回目: err = %v, want nil", i+1, err)
		}
	}
	if tx.decrementCalls != 0 {
		t.Errorf("在庫不足なのに DecrementStock を %d 回呼んだ", tx.decrementCalls)
	}
	if want := []string{"order-1/pi_123"}; !reflect.DeepEqual(gateway.gotRefund, want) {
		t.Errorf("返金 = %v, want %v（1回だけ）", gateway.gotRefund, want)
	}
	if tx.order.Status != models.OrderStatusRefunded {
		t.Errorf("status = %q, want refunded", tx.order.Status)
	}
}

// 返金に失敗したらエラーを返し（Stripe が送り直す）、refunded にはしない。
// 返金のあとで DB に失敗したときもエラーを返す（送り直されたときの返金は、冪等キーで1回にまとまる）
func TestHandleStripeWebhook_RefundErrors(t *testing.T) {
	payload, header := signedEvent(t, "payment_intent.succeeded", "pi_123", testWebhookSecret)

	t.Run("Stripe の返金に失敗", func(t *testing.T) {
		repo, tx := newWebhookFakes()
		tx.stocks[4] = 0
		stripeErr := errors.New("stripe down")
		err := newWebhookServiceWith(repo, &fakeGateway{refundErr: stripeErr}).HandleStripeWebhook(context.Background(), payload, header)
		if !errors.Is(err, stripeErr) {
			t.Errorf("err = %v, want %v", err, stripeErr)
		}
		if tx.order.Status != models.OrderStatusPending {
			t.Errorf("status = %q, want pending", tx.order.Status)
		}
	})
	t.Run("refunded にするところで失敗", func(t *testing.T) {
		repo, tx := newWebhookFakes()
		tx.stocks[4] = 0
		tx.refundedErr = errors.New("connection refused")
		err := newWebhookServiceWith(repo, &fakeGateway{}).HandleStripeWebhook(context.Background(), payload, header)
		if !errors.Is(err, tx.refundedErr) {
			t.Errorf("err = %v, want %v", err, tx.refundedErr)
		}
	})
}

// 知らない PaymentIntent（stripe trigger で作った通知など）は何もせず nil
func TestHandleStripeWebhook_UnknownOrder(t *testing.T) {
	repo, tx := newWebhookFakes()
	payload, header := signedEvent(t, "payment_intent.succeeded", "pi_unknown", testWebhookSecret)

	if err := newWebhookService(repo).HandleStripeWebhook(context.Background(), payload, header); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if tx.decrementCalls != 0 || tx.order.Status != models.OrderStatusPending {
		t.Error("知らない注文なのに在庫か注文を変えた")
	}
}

// DB のエラーはそのまま返す（controller が 500 にして、Stripe が送り直す）。署名のエラーとは区別する
func TestHandleStripeWebhook_DBErrors(t *testing.T) {
	dbErr := errors.New("connection refused")
	payload, header := signedEvent(t, "payment_intent.succeeded", "pi_123", testWebhookSecret)

	t.Run("注文のロックで失敗", func(t *testing.T) {
		repo, tx := newWebhookFakes()
		tx.lockErr = dbErr
		err := newWebhookService(repo).HandleStripeWebhook(context.Background(), payload, header)
		if !errors.Is(err, dbErr) || errors.Is(err, ErrInvalidSignature) {
			t.Errorf("err = %v, want dbErr", err)
		}
	})
	t.Run("在庫を減らすところで失敗すると paid にしない", func(t *testing.T) {
		repo, tx := newWebhookFakes()
		tx.decErr = dbErr
		err := newWebhookService(repo).HandleStripeWebhook(context.Background(), payload, header)
		if !errors.Is(err, dbErr) {
			t.Errorf("err = %v, want dbErr", err)
		}
		if tx.order.Status != models.OrderStatusPending {
			t.Errorf("status = %q, want pending", tx.order.Status)
		}
	})
}

func strPtr(s string) *string { return &s }

// 放置された注文：PaymentIntent を取り消せたもの・PaymentIntent が無いものだけを canceled にすること。
// 取り消してはいけない（払われている途中など）・取り消しに失敗した注文は pending のまま、次の注文へ進むこと
func TestCancelStaleOrders(t *testing.T) {
	paymentRepo := &fakePaymentRepo{
		staleOrders: []models.Order{
			{ID: "o-abandoned", StripePaymentIntentID: strPtr("pi_abandoned")},
			{ID: "o-no-pi"},
			{ID: "o-paying", StripePaymentIntentID: strPtr("pi_paying")},
			{ID: "o-stripe-error", StripePaymentIntentID: strPtr("pi_error")},
			{ID: "o-paid-meanwhile", StripePaymentIntentID: strPtr("pi_paid_meanwhile")},
			{ID: "o-db-error", StripePaymentIntentID: strPtr("pi_db_error")},
		},
		cancelChanged: map[string]bool{"o-paid-meanwhile": false},
		cancelErr:     map[string]error{"o-db-error": errors.New("connection refused")},
	}
	gateway := &fakeGateway{
		cancelResult: map[string]bool{"pi_paying": false},
		cancelErr:    map[string]error{"pi_error": errors.New("stripe down")},
	}
	svc := NewPaymentService(&fakeProductRepo{}, paymentRepo, gateway, "whsec_test")

	before := time.Now()
	n, err := svc.CancelStaleOrders(context.Background(), time.Hour)
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if n != 2 {
		t.Errorf("canceled = %d, want 2（o-abandoned と o-no-pi）", n)
	}
	if d := before.Add(-time.Hour).Sub(paymentRepo.gotStaleBefore); d < -time.Second || d > time.Second {
		t.Errorf("createdBefore = %v, want 1時間前", paymentRepo.gotStaleBefore)
	}
	wantPI := []string{"pi_abandoned", "pi_paying", "pi_error", "pi_paid_meanwhile", "pi_db_error"}
	if !reflect.DeepEqual(gateway.gotCancelPI, wantPI) {
		t.Errorf("Stripe で取り消そうとした = %v, want %v", gateway.gotCancelPI, wantPI)
	}
	wantMarked := []string{"o-abandoned", "o-no-pi", "o-paid-meanwhile", "o-db-error"}
	if !reflect.DeepEqual(paymentRepo.gotCanceledOrder, wantMarked) {
		t.Errorf("canceled にしようとした = %v, want %v", paymentRepo.gotCanceledOrder, wantMarked)
	}
}

// 一覧を読めないときはエラーを返し、Stripe も呼ばないこと
func TestCancelStaleOrders_ListError(t *testing.T) {
	dbErr := errors.New("connection refused")
	gateway := &fakeGateway{}
	svc := NewPaymentService(&fakeProductRepo{}, &fakePaymentRepo{staleErr: dbErr}, gateway, "whsec_test")
	if _, err := svc.CancelStaleOrders(context.Background(), time.Hour); !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want %v", err, dbErr)
	}
	if len(gateway.gotCancelPI) != 0 {
		t.Error("一覧を読めないのに Stripe を呼んでいる")
	}
}
