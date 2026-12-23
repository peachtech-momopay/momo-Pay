// 店舗の id。今は店舗が1つだけ（seed.sql・クラウドの stores の1行）なので、ここで固定する。
// store_id を送る API（GET /products/scan など）を呼ぶときは、数字を直接書かずにこれを使う
export const STORE_ID = 1;

// 購入できる最低の合計金額（円）。Stripe で決済できる最低額で、Go も50円未満は 400 を返す。
// 画面でも先に止めて、購入ボタンを押せないようにする
export const MIN_CHARGE_AMOUNT = 50;

// 在庫追加で1回に足せる数の上限（Go の dto/request/inventory.go の max と同じ）
export const MAX_ADD_QUANTITY = 10_000;
