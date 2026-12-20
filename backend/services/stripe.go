package services

import (
	"context"

	"github.com/stripe/stripe-go/v87"
)

// PaymentGateway は Stripe とのやり取り。
// PaymentService のテストで本物の Stripe を呼ばずに済むように interface にしている
type PaymentGateway interface {
	CreatePaymentIntent(ctx context.Context, orderID string, amount int) (*CreatedPaymentIntent, error)
	CancelAbandonedPaymentIntent(ctx context.Context, paymentIntentID string) (bool, error)
}

// CreatedPaymentIntent は、作った PaymentIntent のうち使う値だけ
type CreatedPaymentIntent struct {
	ID           string // pi_…。orders.stripe_payment_intent_id に入れる
	ClientSecret string // フロントの Payment Element に渡す
}

type stripeGateway struct {
	sc *stripe.Client
}

// NewStripeGateway は、シークレットキー（sk_test_…）で Stripe を呼ぶ PaymentGateway を返す
func NewStripeGateway(secretKey string) PaymentGateway {
	return &stripeGateway{sc: stripe.NewClient(secretKey)}
}

// CreatePaymentIntent は、注文の支払いの準備（PaymentIntent）を Stripe に作ってもらう。
// この時点ではお金は動かない（カードで払われたら Webhook で知らされる）
func (g *stripeGateway) CreatePaymentIntent(ctx context.Context, orderID string, amount int) (*CreatedPaymentIntent, error) {
	pi, err := g.sc.V1PaymentIntents.Create(ctx, newPaymentIntentParams(orderID, amount))
	if err != nil {
		return nil, err
	}
	return &CreatedPaymentIntent{ID: pi.ID, ClientSecret: pi.ClientSecret}, nil
}

// newPaymentIntentParams は、PaymentIntent を作るときに Stripe に送る中身を作る。
//   - amount は円の数そのまま。円は小数の無い通貨なので ×100 しない（×100 すると100倍の金額になる）
//   - 個人情報は送らない。Customer・ReceiptEmail・SetupFutureUsage は付けず、metadata も order_id だけ
//   - 冪等キーを注文ごとに決めて、同じ注文で PaymentIntent が二重にできないようにする
func newPaymentIntentParams(orderID string, amount int) *stripe.PaymentIntentCreateParams {
	params := &stripe.PaymentIntentCreateParams{
		Amount:   stripe.Int64(int64(amount)),
		Currency: stripe.String(stripe.CurrencyJPY),
		AutomaticPaymentMethods: &stripe.PaymentIntentCreateAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true), // フロントの Payment Element に必要
		},
	}
	params.AddMetadata("order_id", orderID)
	params.SetIdempotencyKey("pi-" + orderID)
	return params
}

// CancelAbandonedPaymentIntent は、まだ払われていない PaymentIntent を Stripe で取り消す。
// 取り消した（もともと取り消されていた）ら true。支払い中・支払い済みなど、取り消してはいけない状態なら何もせず false。
// 先に Stripe で取り消すので、そのあとで払われて「canceled の注文にお金だけ入る」ことは起きない
func (g *stripeGateway) CancelAbandonedPaymentIntent(ctx context.Context, paymentIntentID string) (bool, error) {
	pi, err := g.sc.V1PaymentIntents.Retrieve(ctx, paymentIntentID, nil)
	if err != nil {
		return false, err
	}
	switch pi.Status {
	case stripe.PaymentIntentStatusCanceled:
		return true, nil
	case stripe.PaymentIntentStatusRequiresPaymentMethod, stripe.PaymentIntentStatusRequiresConfirmation:
		// カードを入れていない・拒否されたまま。取り消してよい
	default:
		// requires_action（3D セキュアやコンビニ払いの途中）・processing・succeeded などは触らない
		return false, nil
	}
	params := &stripe.PaymentIntentCancelParams{
		CancellationReason: stripe.String(string(stripe.PaymentIntentCancellationReasonAbandoned)),
	}
	if _, err := g.sc.V1PaymentIntents.Cancel(ctx, paymentIntentID, params); err != nil {
		return false, err
	}
	return true, nil
}
