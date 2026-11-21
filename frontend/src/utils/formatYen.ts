// 金額を「¥1,000」の形にする（#38 の feat/cart-list から取り込んだ）
export const formatYen = (value: number) => `¥${value.toLocaleString("ja-JP")}`;
