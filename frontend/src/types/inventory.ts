// Go の在庫の API でやり取りする形（docs/api.md）。JSON のキーは snake_case のまま

// POST /staff/stock で送る形。店舗は送らない（Go がログイン中のスタッフの店舗を使う）
export type AddStockRequest = {
  barcode: string;
  add_quantity: number; // 1以上 MAX_ADD_QUANTITY 以下
};

// POST /staff/stock のレスポンス。quantity は足したあとの在庫数
export type Stock = {
  id: number;
  name: string;
  volume_ml: number | null;
  quantity: number;
};
