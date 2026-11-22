// カートを Go に送って注文を作り、支払いモーダルに渡す client_secret を受け取る（docs/flow.md の 2. ①）。
// 通信と状態だけを持ち、画面（支払いモーダル）は持たない
import { useEffect, useRef, useState } from "react";
import { STORE_ID } from "../constants";
import { ApiError } from "../services/apiClient";
import * as paymentService from "../services/paymentService";
import type { CartItem, CheckoutResponse, Order } from "../types";

// Go が合計50円未満のときに返すエラーの文言（backend/services/payment.go の ErrBelowMinimumAmount）
const BELOW_MINIMUM_ERROR = "total amount must be at least 50 yen";

export const usePayment = () => {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [checkoutResult, setCheckoutResult] = useState<CheckoutResponse | null>(
    null,
  );
  // 二重送信を防ぐ。state の loading は次の描画まで変わらないので、素早い2回タップは ref で止める
  const sendingRef = useRef(false);

  const checkout = async (items: CartItem[]) => {
    if (sendingRef.current) return;
    sendingRef.current = true;
    setLoading(true);
    setError(null);
    try {
      const res = await paymentService.checkout({
        store_id: STORE_ID,
        // 価格や合計は送らない。Go が DB の価格で計算する（フロントの値を書き換えられても安く買えないように）
        items: items.map((item) => ({
          product_id: item.id,
          quantity: item.quantity,
        })),
      });
      setCheckoutResult(res);
    } catch (e) {
      setError(checkoutErrorMessage(e, items));
    } finally {
      sendingRef.current = false;
      setLoading(false);
    }
  };

  // 支払いモーダルを閉じたとき。作った注文は pending のまま残るが、お金も在庫も動いていないので害はない
  const reset = () => {
    setCheckoutResult(null);
    setError(null);
  };

  return {
    checkout,
    reset,
    loading,
    error,
    orderId: checkoutResult?.order_id ?? null,
    clientSecret: checkoutResult?.client_secret ?? null,
    totalAmount: checkoutResult?.total_amount ?? null,
  };
};

// 完了画面で注文の状態を見に行く間隔と回数。2秒おきに15回（30秒ほど）で打ち切る
const POLL_INTERVAL_MS = 2_000;
const MAX_POLLS = 15;

// checking：確かめている途中、settled：paid か refunded になった、
// timeout：30秒たっても pending のまま（在庫不足のときもここ）か、通信に失敗し続けた、notFound：注文が無い（404）
export type OrderCheckPhase = "checking" | "settled" | "timeout" | "notFound";

// 支払いのあと、Webhook で注文が paid（または refunded）になるのを待つ（docs/flow.md の 2. ④）。
// Webhook は少し遅れて届くので、GET /orders/{id} を数秒おきに呼ぶ。画面を離れたら止める
export const useOrderStatus = (orderId: string) => {
  const [phase, setPhase] = useState<OrderCheckPhase>("checking");
  const [order, setOrder] = useState<Order | null>(null);

  useEffect(() => {
    let cancelled = false;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let polls = 0;

    // 前の問い合わせが返ってから次を予約する（setInterval だと遅いときに問い合わせが重なる）
    const check = async () => {
      polls += 1;
      try {
        const latest = await paymentService.getOrder(orderId);
        if (cancelled) return;
        setOrder(latest);
        if (latest.status !== "pending") {
          setPhase("settled");
          return;
        }
      } catch (e) {
        if (cancelled) return;
        if (e instanceof ApiError && e.status === 404) {
          setPhase("notFound");
          return;
        }
        // 通信の失敗は、次の回でもう一度確かめる
      }
      if (polls >= MAX_POLLS) {
        setPhase("timeout");
        return;
      }
      timer = setTimeout(() => void check(), POLL_INTERVAL_MS);
    };

    void check();
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [orderId]);

  return { phase, order };
};

// POST /checkout の失敗を、お客さんに見せる文言にする
function checkoutErrorMessage(e: unknown, items: CartItem[]): string {
  if (!(e instanceof ApiError)) {
    return "通信に失敗しました。もう一度お試しください";
  }
  switch (e.status) {
    case 409: {
      // Go は足りない商品の id を返す（{"error":"out of stock","product_id":1}）ので、商品名を出す
      const name = items.find((i) => i.id === outOfStockProductId(e.body))?.name;
      return name
        ? `「${name}」の在庫が足りません。個数を減らしてください`
        : "在庫が足りない商品があります。個数を減らしてください";
    }
    case 400:
      if (e.message === BELOW_MINIMUM_ERROR) {
        return "50円以上から購入できます";
      }
      // 登録が消えた商品などが入っている
      return "購入できない商品がカートに入っています。削除してからもう一度お試しください";
    case 502:
      return "決済の準備に失敗しました。もう一度お試しください";
    default:
      return "通信に失敗しました。もう一度お試しください";
  }
}

// 409 の body から product_id を取り出す。形が違えば undefined
function outOfStockProductId(body: unknown): number | undefined {
  if (
    typeof body === "object" &&
    body !== null &&
    "product_id" in body &&
    typeof body.product_id === "number"
  ) {
    return body.product_id;
  }
  return undefined;
}
