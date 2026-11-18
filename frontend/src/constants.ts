// 店舗の id。今は店舗が1つだけ（seed.sql・クラウドの stores の1行）なので、ここで固定する。
// store_id を送る API（GET /products/scan など）を呼ぶときは、数字を直接書かずにこれを使う
export const STORE_ID = 1;
