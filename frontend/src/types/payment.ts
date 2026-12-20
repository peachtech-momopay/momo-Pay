// Go の決済の API でやり取りする形（docs/api.md）。JSON のキーは snake_case のまま

// POST /checkout で送る形。価格や合計は送らない（Go が DB の価格で計算する）
export type CheckoutRequest = {
  store_id: number;
  items: { product_id: number; quantity: number }[];
};

// POST /checkout のレスポンス。client_secret は支払いモーダル（Stripe の Payment Element）に渡す。
// total_amount は Go が DB の価格で計算した合計（円）
export type CheckoutResponse = {
  order_id: string;
  client_secret: string;
  total_amount: number;
};

// 注文の状態（docs/database.md）。
// pending：支払い待ち（在庫不足で止まったときもこのまま）、paid：支払い済み、refunded：返金した、
// canceled：支払われないまま1時間ほどたったので取り消した
export type OrderStatus = "pending" | "paid" | "refunded" | "canceled";

// GET /orders/{id} のレスポンス
export type Order = {
  order_id: string;
  status: OrderStatus;
  total_amount: number;
};
