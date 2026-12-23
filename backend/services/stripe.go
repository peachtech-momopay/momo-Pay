package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/stripe/stripe-go/v87"
)

// PaymentGateway は Stripe とのやり取り。
// PaymentService のテストで本物の Stripe を呼ばずに済むように interface にしている
type PaymentGateway interface {
	CreatePaymentIntent(ctx context.Context, orderID string, amount int) (*CreatedPaymentIntent, error)
	CancelAbandonedPaymentIntent(ctx context.Context, paymentIntentID string) (bool, error)
	Refund(ctx context.Context, orderID, paymentIntentID string) error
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

// Refund は、支払い済みの PaymentIntent を全額返金する。同じ注文で何度呼んでも、返金は1回だけ。
// すでに返金されていれば nil（返金したあとで DB の COMMIT に失敗し、通知が届き直したとき）
func (g *stripeGateway) Refund(ctx context.Context, orderID, paymentIntentID string) error {
	refund, err := g.sc.V1Refunds.Create(ctx, newRefundParams(orderID, paymentIntentID))
	return refundResult(refund, err)
}

// newRefundParams は、返金するときに Stripe に送る中身を作る。
//   - amount を付けないので全額返金になる
//   - 冪等キーは注文 ID から作る。ランダムにすると、通知が届き直すたびに別の返金になる
func newRefundParams(orderID, paymentIntentID string) *stripe.RefundCreateParams {
	params := &stripe.RefundCreateParams{PaymentIntent: stripe.String(paymentIntentID)}
	params.AddMetadata("order_id", orderID)
	params.SetIdempotencyKey("refund-" + orderID)
	return params
}

// refundResult は、返金できたかを Stripe の返事から決める。
// 冪等キーは Stripe が24時間ほどで忘れるので、そのあとの再送では「返金済み」のエラーになる。これは成功とみなす
func refundResult(refund *stripe.Refund, err error) error {
	var stripeErr *stripe.Error
	if errors.As(err, &stripeErr) && stripeErr.Code == stripe.ErrorCodeChargeAlreadyRefunded {
		return nil
	}
	if err != nil {
		return err
	}
	if refund.Status == stripe.RefundStatusFailed || refund.Status == stripe.RefundStatusCanceled {
		return fmt.Errorf("refund %s is %s", refund.ID, refund.Status)
	}
	return nil
}
