// 商品の API（docs/api.md）。通信そのものは apiClient の apiFetch に任せる
import type {
  CreateProductRequest,
  ProductScan,
  StaffProduct,
} from "../types";
import { apiFetch } from "./apiClient";

// バーコードから商品を1件取る（GET /products/scan）。storeId には STORE_ID を渡す。
// 商品が無ければ ApiError（status 404）。在庫が0でも 200 で返り、in_stock が false になる
export function scan(storeId: number, barcode: string): Promise<ProductScan> {
  const query = new URLSearchParams({ store_id: String(storeId), barcode });
  return apiFetch<ProductScan>(`/products/scan?${query}`);
}

// 自分の店舗の商品一覧（GET /staff/products）。スタッフ用
export function listStaffProducts(): Promise<StaffProduct[]> {
  return apiFetch<StaffProduct[]>("/staff/products");
}

// 商品を登録する（POST /staff/products）。作った商品が返る。
// 同じ店舗に同じバーコードがあれば ApiError（status 409）
export function createStaffProduct(
  input: CreateProductRequest,
): Promise<StaffProduct> {
  return apiFetch<StaffProduct>("/staff/products", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export type CreateProductInput = {
  barcode: string;
  name: string;
  volume_ml: number | null;
  price: number;
  quantity: number;
}
// 商品を登録する
export async function createProduct(
  product: CreateProductInput,
): Promise<void> {
  await apiFetch<unknown>("/staff/products", {
    method: "POST",
    body: JSON.stringify(product),
  });
}