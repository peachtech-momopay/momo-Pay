# API

> API を作る人・呼ぶ人が、リクエストとレスポンスの形を確かめるときに見る。処理の順番は [flow.md](flow.md) にある。

## 共通のきまり
- パスはすべて `/api/v1` から始まる。JSON のキーは snake_case
- `/webhooks/stripe` 以外は、`Authorization: Bearer <Supabase のアクセストークン>` が必要
- ログイン・サインアップ・ログアウトは、フロントから Supabase Auth を直接使う（Go の API はない）

| メソッド | パス | 使える人 | 何をする |
| --- | --- | --- | --- |
| GET | [/me](#get-me) | ログイン中 | 自分の role と店舗を返す |
| GET | [/products/scan](#get-productsscan) | ログイン中 | バーコードから商品を1件返す |
| POST | [/checkout](#post-checkout) | ログイン中 | 注文を作って支払いの準備をする |
| GET | [/orders/{id}](#get-ordersid) | 注文した本人 | 注文の状態を返す |
| POST | [/webhooks/stripe](#post-webhooksstripe) | Stripe | 支払い成功の通知を受ける |
| POST | [/staff/claim](#post-staffclaim) | ログイン中 | 招待コードでスタッフになる |
| GET | [/staff/products](#get-staffproducts) | スタッフ | 自分の店舗の商品一覧 |
| POST | [/staff/products](#post-staffproducts) | スタッフ | 商品を登録する |
| POST | [/staff/stock](#post-staffstock) | スタッフ | 在庫を足す |

### エラーの形

| ステータス | いつ | 例 |
| --- | --- | --- |
| 400 | 入力がおかしい | `{"error":"barcode is required"}` |
| 401 | トークンがない・無効 | `{"error":"unauthorized"}` |
| 403 | スタッフ用 API をスタッフ以外が呼んだ | `{"error":"forbidden"}` |
| 404 | 見つからない | `{"error":"product not found"}` |
| 409 | 在庫が足りない・すでにある | `{"error":"out of stock","product_id":1}` |

---

## GET /me
ログイン中のユーザーの情報。ログイン後の行き先を決めるのに使う（staff → `/staff`、user → `/`）。一般ユーザーの `store_id` は `null`。

```json
{ "user_id": "9572af38-…", "role": "staff", "store_id": 1 }
```

## GET /products/scan
`?store_id=1&barcode=4901234567890`

```json
{ "id": 1, "name": "お茶", "volume_ml": 500, "price": 150, "in_stock": true }
```
- `name` は容量を含まない名前、`volume_ml` は容量（ml）。容量で分かれない商品は `null`。画面には「お茶 500ml」のようにつなげて出す（フロントの `utils/productLabel.ts`）
- 商品がなければ 404
- 在庫が0でも 200 で返し、`in_stock: false` にする

## POST /checkout
リクエスト
```json
{ "store_id": 1, "items": [ { "product_id": 1, "quantity": 2 }, { "product_id": 5, "quantity": 1 } ] }
```
レスポンス
```json
{ "order_id": "3f2a…", "client_secret": "pi_…_secret_…", "total_amount": 500 }
```
- **金額は受け取らない。** Go が DB の価格で合計を計算する
- `items` は1件以上、`quantity` は1以上
- 在庫が足りない商品があれば 409、合計が50円未満なら 400
- 成功すると、注文（pending）と明細を作り、PaymentIntent（`amount`＝合計、`currency`＝jpy、`metadata.order_id`）を作る
- role では止めない（スタッフのアカウントで買わせないのは、フロントのガードの役目）

## GET /orders/{id}
```json
{ "order_id": "3f2a…", "status": "paid", "total_amount": 500 }
```
- `status` は pending / paid / refunded / canceled（意味は [database.md](database.md#注文の状態)）
- 本人の注文でなければ 404

## POST /webhooks/stripe
Stripe からの通知専用。中で何をするかは [flow.md の「③ 支払いを確定する」](flow.md#2-決済する)。
- `Stripe-Signature` ヘッダーで署名を確かめる。失敗したら 400
- 処理するのは `payment_intent.succeeded` だけ
- 在庫不足で返金したとき・知らない注文・2回目の通知も 200 を返す。DB や返金に失敗したときだけ 500 を返し、Stripe に送り直してもらう

## POST /staff/claim
```json
{ "invite_code": "xxxx" }
```
→ `{ "role": "staff", "store_id": 1 }`
- コードが違えば 400（ユーザーとしては登録済みのまま）
- すでにスタッフの人がもう一度送っても、同じ結果を返す

## GET /staff/products
```json
[ { "id": 1, "barcode": "4901234567890", "name": "お茶", "volume_ml": 500, "price": 150, "quantity": 12 } ]
```
- 自分の店舗の商品だけを返す

## POST /staff/products
```json
{ "barcode": "4901234567890", "name": "お茶", "volume_ml": 500, "price": 150, "quantity": 12 }
```
→ 201 で、作った商品を返す
- `barcode` は必須で、数字だけの8桁か13桁（JAN）
- `name` は必須。前後の空白は取り、空白だけなら 400。容量は名前に入れず `volume_ml` に入れる
- `volume_ml` は任意。送るなら1以上、容量で分かれない商品は省くか `null`
- `price` と `quantity` は0以上
- 同じ店舗に同じバーコードがあれば 409

## POST /staff/stock
```json
{ "barcode": "4901234567890", "add_quantity": 6 }
```
→ `{ "id": 1, "name": "お茶", "volume_ml": 500, "quantity": 18 }`（`quantity` は足したあとの在庫数）
- `add_quantity` は1以上10000以下（個数の欄にバーコードを入れてしまうようなミスを止めるため、上限がある）
- 自分の店舗にそのバーコードの商品がなければ 404
