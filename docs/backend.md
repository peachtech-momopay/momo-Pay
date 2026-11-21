# バックエンド（backend/）

> Go のファイルを作るときに見る。ファイル名に接尾辞は付けない（`controllers/product.go`。`product_controller.go` にはしない）。

## 3つの層
リクエストは上から順に流れる。計算や条件分岐は services だけに書く。

| 層 | フォルダ | やること | やらないこと |
| --- | --- | --- | --- |
| 受け取る | `controllers/` | JSON を受け取り、dto で入力を確かめ、services を呼んで結果を返す | 計算・SQL |
| 考える | `services/` | 在庫の確認、合計の計算、Stripe の操作など | SQL を直接書く |
| DB とやり取り | `repositories/` | SQL を発行して保存・取得するだけ | 判定 |

例：`POST /checkout` なら
1. `controllers/payment.go` が受け取り、`dto/request/payment.go` で入力を確かめる
2. `services/payment.go` が DB の価格で合計を計算し、在庫を確かめ、Stripe に PaymentIntent を作る
3. `repositories/payment.go` が orders と order_items に書き込む

## 全体

```
backend/
├── main.go          ルートの登録
├── middleware/      受け取る前のチェック（ログイン・スタッフ）
├── controllers/     受け取る層
├── services/        考える層
├── repositories/    DB とやり取りする層
├── models/          テーブルと1対1の構造体
├── dto/
│   ├── request/     受け取る JSON の形（Gin の binding タグで入力を確かめる）
│   └── response/    返す JSON の形
├── config/          DB 接続・環境変数
└── errors/          共通のエラー（在庫不足など）
```

## ミドルウェアとルートの組み方
`middleware/auth.go` に2つある。
- **Auth**：Supabase の JWT を確かめて user_id を取り出す。無効なら 401
- **RequireStaff**：role が staff でなければ 403

`main.go` では、ログインが必要なルートだけのグループを作って Auth を付け、スタッフ用のルートにはさらに RequireStaff を付ける。

```
/api/v1
├── POST /webhooks/stripe      ログイン不要（Stripe の署名で確かめる）
└── [Auth]
    ├── GET  /me
    ├── GET  /products/scan
    ├── POST /checkout
    ├── GET  /orders/:id
    ├── POST /staff/claim      スタッフになる前に呼ぶので RequireStaff の外
    └── [RequireStaff]
        ├── GET  /staff/products
        ├── POST /staff/products
        └── POST /staff/stock
```

## 環境変数
全部の項目と書き方は `backend/.env.example` にある。ローカルは `backend/.env` を起動時に読み、Render などではダッシュボードの環境変数で渡す。
ここには、公開 URL で動かすときに変えるものを書く。

| 変数 | 未設定のとき | 中身 |
| --- | --- | --- |
| `ALLOWED_ORIGINS` | `http://localhost:5173` | ブラウザから API を呼んでよいフロントのオリジン（CORS）。複数はカンマ区切り。`https://` から書き、パスは付けない |
| `PORT` | `8080` | Go が待ち受けるポート。Render は PORT を自分で設定するので、Render では入れなくてよい |

CORS は `main.go` で全ルートに付けている（gin-contrib/cors）。
- 許可していないオリジンからブラウザで呼ぶと 403 になる。フロントを公開したら、その URL を `ALLOWED_ORIGINS` に足す
- 許可しているヘッダーは `Content-Type` と `Authorization`（BE-2 でトークンを送るため）など
- Stripe の Webhook のようにブラウザ以外から来るリクエストには Origin が無いので、CORS では止まらない

## ファイル一覧

**models/**（テーブルは [database.md](database.md)）
- `User`・`Store`・`Product`（在庫数も持つ）・`Order`・`OrderItem`

**controllers/** と **dto/**
| ファイル | 担当する API | dto で確かめること |
| --- | --- | --- |
| auth.go | `/me`、`/staff/claim` | 招待コードがあるか |
| product.go | `/products/scan`、`/staff/products` | 価格・在庫が0以上か |
| payment.go | `/checkout`、`/orders/{id}`、`/webhooks/stripe` | items が1件以上、quantity が1以上か |
| inventory.go | `/staff/stock` | barcode があるか、足す数が1以上か |

**services/**
- `AuthService`：招待コードの確認（ログインそのものは Supabase Auth）
- `ProductService`：スキャン時の商品取得、スタッフの商品一覧・登録
- `PaymentService`：在庫の確認・注文の作成・PaymentIntent の作成、Webhook での在庫の減算と返金
- `InventoryService`：在庫の追加

**repositories/**
- `user.go`：profiles
- `store.go`：stores（招待コードの照合）
- `product.go`：products（在庫の増減もここ）
- `payment.go`：orders・order_items
