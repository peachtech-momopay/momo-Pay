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
- さらに、anon・authenticated からは public のテーブル・シーケンス・関数の権限をすべて外している（RLS と二重の守り）。これから作るテーブルにも既定で付かない
- 金額はすべて税込・円の整数
- `created_at` はすべて NOT NULL（Go のモデルが `time.Time` で、NULL を読めないため）
- Postgres は外部キーに自動でインデックスを作らないので、外部キーの列には自分でインデックスを付ける（複合 UNIQUE の先頭の列なら不要）

## stores（店舗）
今はトラコンの1行だけ。画面からは作らず、`seed.sql` で入れる。

| 列 | 型 | 制約 | 説明 |
| --- | --- | --- | --- |
| id | bigint | PK, IDENTITY | トラコン＝1 |
| name | text | NOT NULL | 店舗名 |
| staff_invite_code | text | NOT NULL, UNIQUE | スタッフの招待コード。外に漏らさない |
| created_at | timestamptz | NOT NULL, DEFAULT now() | |

- 店舗名は空白だけにできない（`stores_name_check`）

`seed.sql` の招待コードはリポジトリに入るので、クラウドの DB には別のコードを入れる。

## profiles（ユーザー）
`auth.users` と1対1。サインアップすると、DB のトリガーで自動的に1行できる（role は user）。

| 列 | 型 | 制約 | 説明 |
| --- | --- | --- | --- |
| id | uuid | PK, → auth.users(id) ON DELETE CASCADE | Supabase Auth のユーザー ID と同じ |
| display_name | text | | 空でもよい |
| role | text | NOT NULL, DEFAULT 'user', 'user' か 'staff' | 招待コードが正しいと Go が staff にする |
| store_id | bigint | → stores(id), NULL 可 | スタッフの店舗。一般ユーザーは NULL |
| created_at | timestamptz | NOT NULL, DEFAULT now() | |

- `CHECK ((role = 'staff') = (store_id IS NOT NULL))`：staff は必ず店舗を持ち、user は持たない。staff にするときは role と store_id を同じ UPDATE で変える
- auth のユーザーを消すと profiles の行も消える。ただし注文があるユーザーは、orders の外部キーで止まって消せない（注文の履歴を残すため）

## products（商品と在庫）
同じバーコードでも、店舗が違えば別の行になる。

| 列 | 型 | 制約 | 説明 |
| --- | --- | --- | --- |
| id | bigint | PK, IDENTITY | |
| store_id | bigint | NOT NULL, → stores(id) | |
| barcode | text | NOT NULL, 数字8桁か13桁 | JAN コード。先頭の0が消えないよう text |
| name | text | NOT NULL, 空白だけは不可 | 容量を含まない名前（「いろはす」） |
| volume_ml | integer | NULL 可, > 0 | 容量（ml）。容量で分かれない商品は NULL |
| price | integer | NOT NULL, >= 0 | 税込 |
| quantity | integer | NOT NULL, DEFAULT 0, >= 0 | 在庫数 |
| created_at, updated_at | timestamptz | NOT NULL, DEFAULT now() | updated_at は行を変えるたびにトリガー（`products_set_updated_at`）が今の時刻にする |

- `UNIQUE (store_id, barcode)`：同じ店舗に同じバーコードは1つだけ
- `UNIQUE (id, store_id)`：order_items の複合外部キーの参照先にするため（id だけでも一意なので、中身は変わらない）
- `quantity >= 0` は保険。在庫は Go が確かめてから減らすが、確認が漏れても DB が止める

### シリーズ商品（同じ名前で容量違い）
「いろはす 300ml・500ml・1000ml・2000ml」のような商品は、**name を同じ「いろはす」にして、volume_ml で分ける**。バーコードは容量ごとに違うので、行も容量ごとに1つ。

| barcode | name | volume_ml |
| --- | --- | --- |
| 4900000000115 | いろはす | 300 |
| 4900000000122 | いろはす | 500 |
| 4900000000139 | いろはす | 1000 |
| 4900000000146 | いろはす | 2000 |

- 画面ではつなげて「いろはす 500ml」と出す（フロントの `utils/productLabel.ts`）
- 名前に容量を書かない（「いろはす 500ml」を name に入れると、シリーズでまとめられなくなる）

## orders（注文）
「購入へ進む」で Go が1行作る。

| 列 | 型 | 制約 | 説明 |
| --- | --- | --- | --- |
| id | uuid | PK, DEFAULT gen_random_uuid() | 完了画面の URL に使う |
| user_id | uuid | NOT NULL, → profiles(id) | 買った人 |
| store_id | bigint | NOT NULL, → stores(id) | |
| status | text | NOT NULL, DEFAULT 'pending' | 下の「注文の状態」。pending・paid・refunded・canceled |
| total_amount | integer | NOT NULL, >= 50 | Go が DB の価格で計算した合計。Stripe の最低決済額が50円 |
| stripe_payment_intent_id | text | UNIQUE | `pi_` で始まる。どの注文の通知かを見分ける |
| created_at | timestamptz | NOT NULL, DEFAULT now() | |
| paid_at | timestamptz | NULL 可 | 支払いが確定した日時。paid なら必ず入っている |
| canceled_at | timestamptz | NULL 可 | 放置された注文を取り消した日時。canceled のときだけ入っている |

- `UNIQUE (id, store_id)`：order_items の複合外部キーの参照先にするため
- インデックス：`(user_id, created_at DESC)`（注文履歴）、`store_id`、pending の注文だけの `created_at`（放置された注文を探す）

### 注文の状態

```
pending ──(在庫を減らせた)──────────────▶ paid
   ├────(在庫が足りず返金)──────────────▶ refunded
   └────(1時間たっても払われない)───────▶ canceled
```
- paid・refunded に変わるのは Webhook のときだけ。カードが拒否されても pending のまま（同じ画面でカードを入れ直せば paid になる）
- canceled は Go が10分おきに付ける（`CancelStaleOrders`）。作ってから1時間たっても pending の注文を、先に Stripe で PaymentIntent を取り消してから canceled にする。カードを入れていない・拒否されたままの PaymentIntent だけを取り消し、3D セキュアやコンビニ払いの途中・支払い済み（在庫不足で止まったもの）は触らない
- paid・refunded・canceled になった注文は二度と変えない。同じ通知が2回届いても在庫を二重に減らさないため

## order_items（注文の中身）
注文と同じタイミングで、商品の種類の数だけ行を作る。

| 列 | 型 | 制約 | 説明 |
| --- | --- | --- | --- |
| id | bigint | PK, IDENTITY | |
| order_id | uuid | NOT NULL | (order_id, store_id) → orders(id, store_id) |
| store_id | bigint | NOT NULL | 注文の店舗と同じ |
| product_id | bigint | NOT NULL | (product_id, store_id) → products(id, store_id) |
| quantity | integer | NOT NULL, > 0 | 個数 |
| unit_price | integer | NOT NULL, >= 0 | 買った時点の価格（`products.price` をコピー）。あとで値段が変わっても記録は変わらない |

- `UNIQUE (order_id, product_id)`：「お茶×2」が「お茶×1」2行に分かれないように
- 複合外部キーで、**注文と違う店舗の商品は明細に入らない**（Go でも確かめているが、漏れても DB が止める）
- インデックス：`(product_id, store_id)`（商品の外部キー用）

例：お茶150円×2とパン200円×1 → 2行（product 1, 2個, 150円）（product 5, 1個, 200円）、`orders.total_amount` は 500
