// Go の API でやり取りする商品の形（docs/api.md）。JSON のキーは snake_case のまま

// GET /products/scan のレスポンス。在庫数は返らず、在庫があるかだけを in_stock で返す
export type ProductScan = {
  id: number;
  name: string;
  price: number;
  in_stock: boolean;
};

// GET /staff/products の1件と、POST /staff/products のレスポンス。スタッフ向けなので在庫数も返る
export type StaffProduct = {
  id: number;
  barcode: string;
  name: string;
  price: number;
  quantity: number;
};

// POST /staff/products で送る形。店舗は送らない（Go がログイン中のスタッフの店舗を使う）
export type CreateProductRequest = {
  barcode: string;
  name: string;
  price: number;
  quantity: number;
};
