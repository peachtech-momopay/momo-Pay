// 在庫の API（docs/api.md）。通信そのものは apiClient の apiFetch に任せる
import type { AddStockRequest, Stock } from "../types";
import { apiFetch } from "./apiClient";

// 自分の店舗の商品の在庫を足す（POST /staff/stock）。足したあとの在庫数が返る。
// 商品が無ければ ApiError（status 404）
export function addStock(input: AddStockRequest): Promise<Stock> {
  return apiFetch<Stock>("/staff/stock", {
    method: "POST",
    body: JSON.stringify(input),
  });
}
