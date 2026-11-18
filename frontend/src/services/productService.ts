// 商品の API（docs/api.md）。通信そのものは apiClient の apiFetch に任せる
import type { ProductScan } from "../types";
import { apiFetch } from "./apiClient";

// バーコードから商品を1件取る（GET /products/scan）。storeId には STORE_ID を渡す。
// 商品が無ければ ApiError（status 404）。在庫が0でも 200 で返り、in_stock が false になる
export function scan(storeId: number, barcode: string): Promise<ProductScan> {
  const query = new URLSearchParams({ store_id: String(storeId), barcode });
  return apiFetch<ProductScan>(`/products/scan?${query}`);
}
