// 在庫数を「在庫あり・在庫わずか・在庫切れ」に分ける（スタッフの商品一覧で使う）
export const LOW_STOCK_MAX = 10; // この数以下なら「在庫わずか」

export const STOCK_STATUSES = ["enough", "low", "out"] as const;
export type StockStatus = (typeof STOCK_STATUSES)[number];

export const stockStatusLabel: Record<StockStatus, string> = {
  enough: "在庫あり",
  low: "在庫わずか",
  out: "在庫切れ",
};

export const stockStatus = (quantity: number): StockStatus => {
  if (quantity <= 0) return "out";
  return quantity <= LOW_STOCK_MAX ? "low" : "enough";
};
