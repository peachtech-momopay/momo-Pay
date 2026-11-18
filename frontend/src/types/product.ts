// Go の API でやり取りする商品の形（docs/api.md）。JSON のキーは snake_case のまま

// GET /products/scan のレスポンス。在庫数は返らず、在庫があるかだけを in_stock で返す
export type ProductScan = {
  id: number;
  name: string;
  price: number;
  in_stock: boolean;
};
