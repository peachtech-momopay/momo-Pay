# フロントエンド（frontend/src/）

> フロントのファイルを作るときに見る。名前は、UI（画面・部品）が PascalCase、ロジック（hooks・services）が camelCase。
> 拡張子は、JSX（`<Button />` のようなタグ）を書くファイルが `.tsx`、書かないファイルが `.ts`。

## 画面と URL

| URL | 画面 | 見られる人 |
| --- | --- | --- |
| `/entry` | `features/auth/Entry`（ログイン・新規登録のボタン） | 誰でも |
| `/login` | `features/auth/LoginForm` | 誰でも |
| `/signup` | `features/auth/RegisterForm`（招待コードは任意） | 誰でも |
| `/` | `features/cart/CartPage`（スキャン＋カート） | user |
| （`/` の上に重ねる） | `features/payment/PaymentModal` | user |
| `/orders/:id/complete` | `features/payment/PaymentComplete` | user |
| `/staff` | `features/inventory/StockManagement`（商品一覧） | staff |
| `/staff/products/new` | `features/product/ProductRegister` | staff |
| `/staff/stock` | `features/inventory/StockAdd` | staff |

**ガードの決まり**（`routes/`）
- `RequireAuth`：ログインしていなければ `/entry` へ
- `RequireRole`：role が違えば戻す。`/staff/*` に staff 以外が来たら `/` へ、`/` と `/orders/*` に staff が来たら `/staff` へ
- `RequireGuest`：ログイン済みの人が `/entry`・`/login` を開いたら `/` へ
- ログインしたら、いったん `/` へ移動するだけでよい。staff なら `RequireRole` が `/staff` へ戻す
- role は `useAuth` が `GET /me` から取る

## 全体

```
src/
├── main.tsx       Vite の入口。App を出すだけ
├── App.tsx        URL と画面の対応（React Router）
├── theme.ts       MUI の部品の色と角丸。画面全体の色は index.css の :root
├── routes/        ログイン・role のガード
├── components/    どの機能でも使う UI 部品
├── features/      機能ごとの画面
├── hooks/         状態の管理
└── services/      通信（Go・Supabase）
```

## components/
特定の機能に依存しない UI 部品。

| 部品 | 役目 |
| --- | --- |
| Button | ボタン（色・サイズの種類を持つ。`icon` で左にアイコンを付ける） |
| Field | 名前を上に置いた入力欄（アイコン・単位・パスワードの表示切り替え） |
| Card | 白い角丸の枠。画面の中身はこの上に置く |
| Icon | 線のアイコン。増やすときは `Icon.tsx` の `paths` に足す |
| Logo | 桃と「ももPay」のロゴ |
| Layout | ログイン中の画面の枠。Header と、スタッフなら StaffNav を付ける |
| StaffNav | スタッフの画面の切り替え（スマホは下部、PC は左） |
| StaffPage | スタッフの各画面の見出し・説明・ボタン |
| Input | 入力欄 |
| Modal | 画面の上に重ねる枠 |
| Header | 上部のロゴとログアウト |
| Footer | 下部のナビ |
| LoadingSpinner | 通信中の表示 |
| Toast | 数秒出る通知（「商品を登録しました」「エラーが発生しました」など） |

## features/
機能ごとのフォルダ。直下に画面本体を置き、その画面でしか使わない部品は `components/` に入れる。ほかの機能でも使えそうになったら、上の共通 `components/` に移してよい。

```
features/
├── auth/
│   ├── AuthPage           3つの画面で共通の枠
│   ├── Entry
│   ├── LoginForm
│   └── RegisterForm
├── cart/                  買う人
│   ├── components/
│   │   ├── BarcodeReader  カメラでバーコードを読む
│   │   ├── ProductCard    カートの商品1つ（個数±・削除）
│   │   └── ProductList    カートの一覧・空のとき・合計
│   └── CartPage
├── payment/               買う人
│   ├── PaymentModal       合計と Stripe の Payment Element
│   └── PaymentComplete    注文の状態を見て、paid ならカートを空にする
├── product/               スタッフ
│   └── ProductRegister    バーコード・商品名・価格・最初の在庫
└── inventory/             スタッフ
    ├── components/
    │   ├── StockSummary   登録数・在庫あり・在庫わずか・在庫切れの件数
    │   └── StockTable     名前・価格・在庫数の表
    ├── StockManagement    商品一覧。登録と在庫追加への入口
    └── StockAdd           スキャンして足す数を入れる
```

## hooks/

| フック | 役目 |
| --- | --- |
| useAuth.ts | ログイン状態と role（`GET /me`）を、どの画面からでも使えるようにする。招待コードを送ったあとは `refreshMe()` で role を取り直す |
| AuthProvider.tsx | useAuth の値を持って配る部品。`main.tsx` で App を包む（ESLint の決まりで、部品とフックは別のファイルにする） |
| useCart.ts | カートの中身と合計。同じ商品は個数+1、個数の増減・削除。localStorage に保存し、決済が成功したら空にする |
| usePayment.ts | カートを `/checkout` に送って client_secret を受け取る。完了画面で注文の状態を確かめる |
| useProducts.ts | 商品の状態 |
| useInventory.ts | 在庫管理の状態 |
| useLocalStorage.ts | ブラウザへの保存（useCart から使う） |

カートの1件（CartItem）は `productId`・`name`・`price`・`quantity` を持つ。

## services/
Go や Supabase との通信はすべてここに書く。**画面やフックから直接 `fetch` しない。**

| ファイル | 役目 |
| --- | --- |
| apiClient.ts | Go への通信の共通設定（接続先・トークンを付ける・エラー処理・タイムアウト） |
| authService.ts | Supabase Auth でのログイン・サインアップ、招待コードの送信 |
| productService.ts | バーコードからの商品取得、スタッフの商品一覧・登録 |
| inventoryService.ts | スタッフの在庫追加 |
| paymentService.ts | `/checkout`、注文の状態の取得 |
| supabaseClient.ts | Supabase の窓口。`createClient` はここで1回だけ |

`supabaseClient` を使ってよいのは `authService`・`apiClient`・`AuthProvider` だけ。商品や注文のデータは、必ず Go の API を通す。
