package services

import (
	"errors"
	"reflect"
	"testing"

	"github.com/stripe/stripe-go/v87"
)

// Stripe に送る中身が決めたとおりか（金額・通貨・metadata・冪等キー、個人情報を送らないこと）
func TestNewPaymentIntentParams(t *testing.T) {
	const orderID = "3f2a0000-0000-0000-0000-000000000001"
	p := newPaymentIntentParams(orderID, 500)

	// 円は ×100 しない
	if p.Amount == nil || *p.Amount != 500 {
		t.Errorf("Amount = %v, want 500", p.Amount)
	}
	if p.Currency == nil || *p.Currency != "jpy" {
		t.Errorf("Currency = %v, want jpy", p.Currency)
	}
	if p.AutomaticPaymentMethods == nil || p.AutomaticPaymentMethods.Enabled == nil || !*p.AutomaticPaymentMethods.Enabled {
		t.Errorf("AutomaticPaymentMethods.Enabled が true になっていない")
	}

	// metadata は order_id だけ（メールや名前を入れない）
	if want := map[string]string{"order_id": orderID}; !reflect.DeepEqual(p.Metadata, want) {
		t.Errorf("Metadata = %v, want %v", p.Metadata, want)
	}

	// 個人情報を Stripe に渡さない
	if p.Customer != nil {
		t.Errorf("Customer = %q, want nil", *p.Customer)
	}
	if p.ReceiptEmail != nil {
		t.Errorf("ReceiptEmail = %q, want nil", *p.ReceiptEmail)
	}
	if p.SetupFutureUsage != nil {
		t.Errorf("SetupFutureUsage = %q, want nil", *p.SetupFutureUsage)
	}

	// 同じ注文なら同じ冪等キー
	if p.IdempotencyKey == nil || *p.IdempotencyKey != "pi-"+orderID {
		t.Errorf("IdempotencyKey = %v, want pi-%s", p.IdempotencyKey, orderID)
	}
}

// 返金は全額（amount を付けない）で、冪等キーは注文ごとに同じこと
func TestNewRefundParams(t *testing.T) {
	p := newRefundParams("order-1", "pi_123")
	if p.PaymentIntent == nil || *p.PaymentIntent != "pi_123" {
		t.Errorf("PaymentIntent = %v, want pi_123", p.PaymentIntent)
	}
	if p.Amount != nil {
		t.Errorf("Amount = %d, want nil（全額返金）", *p.Amount)
	}
	if p.IdempotencyKey == nil || *p.IdempotencyKey != "refund-order-1" {
		t.Errorf("IdempotencyKey = %v, want refund-order-1", p.IdempotencyKey)
	}
}

func TestRefundResult(t *testing.T) {
	tests := []struct {
		name    string
		refund  *stripe.Refund
		err     error
		wantErr bool
	}{
		{"成功", &stripe.Refund{Status: stripe.RefundStatusSucceeded}, nil, false},
		{"処理中（あとで返る）", &stripe.Refund{Status: stripe.RefundStatusPending}, nil, false},
		{"返金済みは成功とみなす", nil, &stripe.Error{Code: stripe.ErrorCodeChargeAlreadyRefunded}, false},
		{"返金できなかった", &stripe.Refund{Status: stripe.RefundStatusFailed}, nil, true},
		{"Stripe のほかのエラー", nil, &stripe.Error{Code: stripe.ErrorCodeRateLimit}, true},
		{"通信の失敗", nil, errors.New("timeout"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := refundResult(tt.refund, tt.err); (err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
