// 決済の API（docs/api.md）。通信そのものは apiClient の apiFetch に任せる
import type { CheckoutRequest, CheckoutResponse, Order } from "../types";
import { apiFetch } from "./apiClient";

// 注文（pending）を作り、支払いに使う client_secret を受け取る（POST /checkout）。
// 在庫が足りなければ ApiError（status 409、body に product_id）、合計が50円未満なら ApiError（status 400）
export function checkout(input: CheckoutRequest): Promise<CheckoutResponse> {
  return apiFetch<CheckoutResponse>("/checkout", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

// 注文の状態を取る（GET /orders/{id}）。自分の注文でなければ ApiError（status 404）
export function getOrder(orderId: string): Promise<Order> {
  return apiFetch<Order>(`/orders/${encodeURIComponent(orderId)}`);
}
