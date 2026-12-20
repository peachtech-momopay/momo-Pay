// Go の API でやり取りする商品の形（docs/api.md）。JSON のキーは snake_case のまま

// GET /products/scan のレスポンス。在庫数は返らず、在庫があるかだけを in_stock で返す
export type ProductScan = {
  id: number;
  name: string; // シリーズ名（「いろはす」）。容量は含まない
  volume_ml: number | null; // 容量（ml）。容量で分かれない商品は null
  price: number;
  in_stock: boolean;
};

// GET /staff/products の1件と、POST /staff/products のレスポンス。スタッフ向けなので在庫数も返る
export type StaffProduct = {
  id: number;
  barcode: string;
  name: string;
  volume_ml: number | null;
  price: number;
  quantity: number;
};

// POST /staff/products で送る形。店舗は送らない（Go がログイン中のスタッフの店舗を使う）
export type CreateProductRequest = {
  barcode: string; // JAN 8桁か13桁の数字
  name: string;
  volume_ml: number | null; // 容量で分かれない商品は null
  price: number;
  quantity: number;
};
