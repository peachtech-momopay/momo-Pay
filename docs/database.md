# データベース

> マイグレーションや SQL を書くときに見る。

## 全体
テーブルは5つ。作る順番は **stores → profiles → products → orders → order_items**（参照される側が先）。

```
stores ──┬──< profiles     スタッフだけ store_id を持つ
         ├──< products     在庫数もここに持つ
         └──< orders >──── profiles（買った人）
                 └──< order_items >── products
```

**全体のルール**
- 5つのテーブルすべてで RLS を有効にし、ポリシーは作らない。フロントに埋め込む anon キーで、Supabase の API から直接読み書きされないようにするため（Go は Postgres に直接つなぐので影響しない）
- 金額はすべて税込・円の整数

## stores（店舗）
今はトラコンの1行だけ。画面からは作らず、`seed.sql` で入れる。

| 列 | 型 | 制約 | 説明 |
| --- | --- | --- | --- |
| id | bigint | PK, IDENTITY | トラコン＝1 |
| name | text | NOT NULL | 店舗名 |
| staff_invite_code | text | NOT NULL, UNIQUE | スタッフの招待コード。外に漏らさない |
| created_at | timestamptz | DEFAULT now() | |

`seed.sql` の招待コードはリポジトリに入るので、クラウドの DB には別のコードを入れる。

## profiles（ユーザー）
`auth.users` と1対1。サインアップすると、DB のトリガーで自動的に1行できる（role は user）。

| 列 | 型 | 制約 | 説明 |
| --- | --- | --- | --- |
| id | uuid | PK, → auth.users(id) | Supabase Auth のユーザー ID と同じ |
| display_name | text | | 空でもよい |
| role | text | NOT NULL, DEFAULT 'user', 'user' か 'staff' | 招待コードが正しいと Go が staff にする |
| store_id | bigint | → stores(id), NULL 可 | スタッフの店舗。一般ユーザーは NULL |
| created_at | timestamptz | DEFAULT now() | |

## products（商品と在庫）
同じバーコードでも、店舗が違えば別の行になる。

| 列 | 型 | 制約 | 説明 |
| --- | --- | --- | --- |
| id | bigint | PK, IDENTITY | |
| store_id | bigint | NOT NULL, → stores(id) | |
| barcode | text | NOT NULL | JAN コード。先頭の0が消えないよう text |
| name | text | NOT NULL | |
| price | integer | NOT NULL, >= 0 | 税込 |
| quantity | integer | NOT NULL, DEFAULT 0, >= 0 | 在庫数 |
| created_at, updated_at | timestamptz | DEFAULT now() | |

- `UNIQUE (store_id, barcode)`：同じ店舗に同じバーコードは1つだけ
- `quantity >= 0` は保険。在庫は Go が確かめてから減らすが、確認が漏れても DB が止める

## orders（注文）
「購入へ進む」で Go が1行作る。

| 列 | 型 | 制約 | 説明 |
| --- | --- | --- | --- |
| id | uuid | PK, DEFAULT gen_random_uuid() | 完了画面の URL に使う |
| user_id | uuid | NOT NULL, → profiles(id) | 買った人 |
| store_id | bigint | NOT NULL, → stores(id) | |
| status | text | NOT NULL, DEFAULT 'pending' | 下の「注文の状態」 |
| total_amount | integer | NOT NULL, >= 50 | Go が DB の価格で計算した合計。Stripe の最低決済額が50円 |
| stripe_payment_intent_id | text | UNIQUE | `pi_` で始まる。どの注文の通知かを見分ける |
| created_at | timestamptz | DEFAULT now() | |
| paid_at | timestamptz | NULL 可 | 支払いが確定した日時 |

### 注文の状態

```
pending ──(在庫を減らせた)──▶ paid
   └────(在庫が足りず返金)──▶ refunded
```
- 変わるのは Webhook のときだけ。カードが拒否されても pending のまま（同じ画面でカードを入れ直せば paid になる）
- paid・refunded になった注文は二度と変えない。同じ通知が2回届いても在庫を二重に減らさないため

## order_items（注文の中身）
注文と同じタイミングで、商品の種類の数だけ行を作る。

| 列 | 型 | 制約 | 説明 |
| --- | --- | --- | --- |
| id | bigint | PK, IDENTITY | |
| order_id | uuid | NOT NULL, → orders(id) | |
| product_id | bigint | NOT NULL, → products(id) | |
| quantity | integer | NOT NULL, > 0 | 個数 |
| unit_price | integer | NOT NULL, >= 0 | 買った時点の価格（`products.price` をコピー）。あとで値段が変わっても記録は変わらない |

- `UNIQUE (order_id, product_id)`：「お茶×2」が「お茶×1」2行に分かれないように

例：お茶150円×2とパン200円×1 → 2行（product 1, 2個, 150円）（product 5, 1個, 200円）、`orders.total_amount` は 500
