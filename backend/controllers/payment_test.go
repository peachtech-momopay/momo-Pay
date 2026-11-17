package controllers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"backend/dto/request"
	"backend/dto/response"
	"backend/middleware"
	"backend/services"

	"github.com/gin-gonic/gin"
)

// fakePaymentService は service の代わり。決めた値を返し、受け取った引数を覚える
type fakePaymentService struct {
	res *response.Checkout
	err error

	called    bool
	gotUserID string
	gotReq    request.CheckoutRequest

	webhookErr    error
	webhookCalled bool
	gotPayload    []byte
	gotSignature  string
}

func (f *fakePaymentService) Checkout(_ context.Context, userID string, req request.CheckoutRequest) (*response.Checkout, error) {
	f.called = true
	f.gotUserID = userID
	f.gotReq = req
	return f.res, f.err
}

// GetOrder は controller のテストを足す次のコミットまで使わない
func (f *fakePaymentService) GetOrder(context.Context, string, string) (*response.Order, error) {
	return nil, errors.New("GetOrder is not faked")
}

func (f *fakePaymentService) HandleStripeWebhook(_ context.Context, payload []byte, signature string) error {
	f.webhookCalled = true
	f.gotPayload = payload
	f.gotSignature = signature
	return f.webhookErr
}

// serveCheckout は、DevAuth で開発用ユーザーが呼んだことにして POST /checkout に body を送る
func serveCheckout(svc services.PaymentService, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/checkout", middleware.DevAuth(testUserID, 1), NewPaymentController(svc).Checkout)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/checkout", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

const validCheckoutBody = `{"store_id":1,"items":[{"product_id":1,"quantity":2},{"product_id":5,"quantity":1}]}`

func TestCheckout(t *testing.T) {
	tests := []struct {
		name     string
		svc      *fakePaymentService
		wantCode int
		wantBody string
	}{
		{
			name:     "成功すると order_id・client_secret・total_amount を返す",
			svc:      &fakePaymentService{res: &response.Checkout{OrderID: "3f2a", ClientSecret: "pi_1_secret_2", TotalAmount: 500}},
			wantCode: http.StatusOK,
			wantBody: `{"order_id":"3f2a","client_secret":"pi_1_secret_2","total_amount":500}`,
		},
		{
			name:     "在庫不足は 409 で、どの商品かも返す",
			svc:      &fakePaymentService{err: &services.OutOfStockError{ProductID: 1}},
			wantCode: http.StatusConflict,
			wantBody: `{"error":"out of stock","product_id":1}`,
		},
		{
			name:     "合計50円未満は 400",
			svc:      &fakePaymentService{err: services.ErrBelowMinimumAmount},
			wantCode: http.StatusBadRequest,
			wantBody: `{"error":"total amount must be at least 50 yen"}`,
		},
		{
			name:     "同じ商品が2回は 400",
			svc:      &fakePaymentService{err: services.ErrDuplicateProduct},
			wantCode: http.StatusBadRequest,
			wantBody: `{"error":"duplicate product_id"}`,
		},
		{
			name:     "無い商品・ほかの店の商品は 400",
			svc:      &fakePaymentService{err: services.ErrProductNotFound},
			wantCode: http.StatusBadRequest,
			wantBody: `{"error":"product not found"}`,
		},
		{
			name:     "Stripe の失敗は 502 で、中身は見せない",
			svc:      &fakePaymentService{err: fmt.Errorf("%w: %v", services.ErrPaymentProvider, errors.New("api key invalid"))},
			wantCode: http.StatusBadGateway,
			wantBody: `{"error":"payment provider error"}`,
		},
		{
			name:     "DB のエラーは 500 で、中身は見せない",
			svc:      &fakePaymentService{err: errors.New("connection refused")},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"error":"internal server error"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serveCheckout(tt.svc, validCheckoutBody)
			if w.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", w.Code, tt.wantCode)
			}
			if w.Body.String() != tt.wantBody {
				t.Errorf("body = %s, want %s", w.Body.String(), tt.wantBody)
			}
		})
	}
}

// serveWebhook は、認証なしで POST /webhooks/stripe に body と Stripe-Signature を送る
func serveWebhook(svc services.PaymentService, body, signature string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/webhooks/stripe", NewPaymentController(svc).StripeWebhook)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/webhooks/stripe", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if signature != "" {
		req.Header.Set("Stripe-Signature", signature)
	}
	r.ServeHTTP(w, req)
	return w
}

func TestStripeWebhook(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode int
		wantBody string
	}{
		{
			name:     "処理できたら（在庫不足・知らない注文・2回目も）200",
			err:      nil,
			wantCode: http.StatusOK,
			wantBody: ``,
		},
		{
			name:     "署名が違えば 400 で、理由は見せない",
			err:      fmt.Errorf("%w: %v", services.ErrInvalidSignature, errors.New("no signatures found matching the expected signature")),
			wantCode: http.StatusBadRequest,
			wantBody: `{"error":"invalid signature"}`,
		},
		{
			name:     "DB のエラーは 500（Stripe が送り直す）で、中身は見せない",
			err:      errors.New("connection refused"),
			wantCode: http.StatusInternalServerError,
			wantBody: `{"error":"internal server error"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serveWebhook(&fakePaymentService{webhookErr: tt.err}, `{"id":"evt_1"}`, "t=1,v1=abc")
			if w.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", w.Code, tt.wantCode)
			}
			if w.Body.String() != tt.wantBody {
				t.Errorf("body = %s, want %s", w.Body.String(), tt.wantBody)
			}
		})
	}
}

// 署名の確認に使うので、ボディは1バイトも変えずに、ヘッダーと一緒に service に渡す
func TestStripeWebhook_PassesRawBodyAndSignature(t *testing.T) {
	body := "{\n  \"id\": \"evt_1\",  \"type\": \"payment_intent.succeeded\"\n}" // 改行や空白もそのまま
	svc := &fakePaymentService{}
	serveWebhook(svc, body, "t=1,v1=abc")

	if string(svc.gotPayload) != body {
		t.Errorf("payload = %q, want %q", svc.gotPayload, body)
	}
	if svc.gotSignature != "t=1,v1=abc" {
		t.Errorf("signature = %q, want t=1,v1=abc", svc.gotSignature)
	}
}

// 上限を超える大きなボディは読まずに 400。service は呼ばない
func TestStripeWebhook_BodyTooLarge(t *testing.T) {
	svc := &fakePaymentService{}
	w := serveWebhook(svc, strings.Repeat("a", maxWebhookBodyBytes+1), "t=1,v1=abc")

	if w.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want %d", w.Code, http.StatusBadRequest)
	}
	if svc.webhookCalled {
		t.Error("大きすぎるボディなのに service を呼んだ")
	}
}

// 買った人はミドルウェアの user_id、店舗と商品は body のものが service に渡ること
func TestCheckout_PassesUserAndItems(t *testing.T) {
	svc := &fakePaymentService{res: &response.Checkout{}}
	serveCheckout(svc, validCheckoutBody)

	if svc.gotUserID != testUserID {
		t.Errorf("userID = %q, want %q（ミドルウェアのユーザー）", svc.gotUserID, testUserID)
	}
	want := request.CheckoutRequest{StoreID: 1, Items: []request.CheckoutItem{{ProductID: 1, Quantity: 2}, {ProductID: 5, Quantity: 1}}}
	if !reflect.DeepEqual(svc.gotReq, want) {
		t.Errorf("req = %+v, want %+v", svc.gotReq, want)
	}
}

// 入力がおかしいときは 400 で、service を呼ばないこと
func TestCheckout_BadRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"JSON でない", `not json`},
		{"store_id が無い", `{"items":[{"product_id":1,"quantity":1}]}`},
		{"items が無い", `{"store_id":1}`},
		{"items が空", `{"store_id":1,"items":[]}`},
		{"quantity が0", `{"store_id":1,"items":[{"product_id":1,"quantity":0}]}`},
		{"quantity がマイナス", `{"store_id":1,"items":[{"product_id":1,"quantity":-1}]}`},
		{"product_id が無い", `{"store_id":1,"items":[{"quantity":1}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakePaymentService{}
			w := serveCheckout(svc, tt.body)
			if w.Code != http.StatusBadRequest {
				t.Errorf("code = %d, want 400", w.Code)
			}
			if svc.called {
				t.Errorf("service が呼ばれた")
			}
		})
	}
}
