package services

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"backend/dto/request"
	"backend/models"
	"backend/repositories"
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

// InTx は Checkout では使わない
func (f *fakePaymentRepo) InTx(context.Context, func(repositories.PaymentTx) error) error {
	return errors.New("InTx is not faked")
}

// fakeGateway は Stripe の代わり。決めた PaymentIntent を返し、受け取った引数を覚える
type fakeGateway struct {
	pi  *CreatedPaymentIntent
	err error

	called     bool
	gotOrderID string
	gotAmount  int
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
	got, err := NewPaymentService(productRepo, paymentRepo, gateway).Checkout(context.Background(), testUserID,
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
			_, err := NewPaymentService(productRepo, paymentRepo, gateway).Checkout(context.Background(), testUserID, checkoutReq(tt.items...))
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

	got, err := NewPaymentService(productRepo, paymentRepo, gateway).Checkout(context.Background(), testUserID,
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

	_, err := NewPaymentService(productRepo, paymentRepo, gateway).Checkout(context.Background(), testUserID,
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

	_, err := NewPaymentService(productRepo, paymentRepo, gateway).Checkout(context.Background(), testUserID,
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
		_, err := NewPaymentService(productRepo, paymentRepo, gateway).Checkout(context.Background(), testUserID,
			checkoutReq(request.CheckoutItem{ProductID: 1, Quantity: 1}))
		if !errors.Is(err, dbErr) {
			t.Errorf("err = %v, want %v", err, dbErr)
		}
	})

	t.Run("注文の作成に失敗したら Stripe は呼ばない", func(t *testing.T) {
		productRepo, paymentRepo, gateway := newCheckoutFakes()
		paymentRepo.createErr = dbErr
		_, err := NewPaymentService(productRepo, paymentRepo, gateway).Checkout(context.Background(), testUserID,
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
		_, err := NewPaymentService(productRepo, paymentRepo, gateway).Checkout(context.Background(), testUserID,
			checkoutReq(request.CheckoutItem{ProductID: 1, Quantity: 1}))
		if !errors.Is(err, dbErr) {
			t.Errorf("err = %v, want %v", err, dbErr)
		}
	})
}
