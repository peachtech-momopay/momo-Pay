package services

import (
	"reflect"
	"testing"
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
