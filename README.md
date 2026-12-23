# momo-Pay

## ローカルDBとデモアカウント

### シードデータを入れる

Docker Desktop を起動してから、リポジトリのフォルダで次のコマンドを打ちます。

```
npx supabase start
npx supabase db reset
```

`db reset` をすると DB が作り直され、全員の手元に同じデータが入ります。

- 店舗「トラコン」（招待コード `local-dev-code`）
- 商品10個。確認用に次の3つがあります
  - チョコ（30円）：50円未満の確認用
  - パン（在庫1）：在庫不足→返金の確認用
  - グミ（在庫0）：在庫切れの確認用

自分で作ったユーザーも消えるので、reset したらデモアカウントを作り直してください。

### ログインに要る環境変数

`npx supabase status` で出る値を、それぞれの `.env` に入れます（書き方は `.env.example` にあります）。

| 入れる先 | 変数 | 値 |
| --- | --- | --- |
| `frontend/.env` | `VITE_SUPABASE_URL` | API URL（`http://127.0.0.1:54321`） |
| `frontend/.env` | `VITE_SUPABASE_ANON_KEY` | anon key（Publishable key） |
| `backend/.env` | `SUPABASE_URL` | API URL（フロントと同じ） |

以前の `backend/.env` にある `DEV_USER_ID`・`JWT_SECRET`・`APP_ENV` は、もう使わないので消してかまいません。

### デモアカウントを作る

フロント（http://localhost:5173）を開き、「新規登録」から作ります。パスワードはローカル専用の好きな値にしてください。

- 買う人：`demo-user@example.com`。招待コードは空のまま
- スタッフ：`demo-staff@example.com`。招待コードに `local-dev-code` を入れる

スタッフは商品一覧（`/staff`）、買う人はカート（`/`）に入ります。買い物とスタッフの操作はアカウントを分けています。

### うまくいかないとき

- Studio でユーザーを削除できない：先に profiles の行を削除してください（profiles はユーザーと一緒に消えない設定にしているため）
- ログインできるのに、すぐ入口の画面に戻される：Go がトークンを確かめられず 401 を返しています。Go のログの `auth:` の行を見て、`backend/.env` の `SUPABASE_URL` がフロントと同じか確かめてください。`signing method HS256 is invalid` と出ていたら `SUPABASE_JWT_SECRET` も要ります
- 「アカウントの情報が見つかりません」と出る：`db reset` でユーザーが消えています。ログアウトして、もう一度新規登録してください
- `db reset` の直後に Authentication の画面がエラーになる：`npx supabase stop` → `npx supabase start` で直ります

## Stripeのつなげ方

### Stripe CLI をインストールする

Stripe のサイトで、自分の環境（Windows / Mac / Linux）のコマンドを選んでインストールしてください。どのフォルダで打っても問題ありません。

https://docs.stripe.com/stripe-cli/install

インストールが完了したら、VSCode を一旦閉じて開き直し、新しいターミナルで次のコマンドを打ちます。

```
stripe --version
```

バージョンが出れば成功です！

`stripe` が見つからないと言われたら、次のコマンドで出るフォルダが環境変数の PATH に入っているか確認してください。

```
npm prefix -g
```

### Stripe にログインする

ターミナルで次のコマンドを打ちます（どのフォルダでもOK）。

```
stripe login
```

Enter を押すとブラウザが開きます。

1. ターミナルとブラウザに同じコードが表示されていることを確認する
2. ももPay の Google アカウントでログインする（アドレスとパスワードは Discord の一般チャンネルを見てください）
3. 環境を選ぶ画面で「**MomoPayサンドボックス**」を選んで承認する
   - 「本番環境」や「テスト環境」は選ばないでください

ターミナルに `Done!` と出たらログイン完了です。

### Webhook を手元に転送する（バックエンドを動かす人向け）

Stripe からの通知（Webhook）を、自分の PC で動いている Go に転送します。

1. Go を起動しておく（`cd backend` → `go run .`）
2. 別のターミナルで次のコマンドを打つ

```
stripe listen --events "payment_intent.succeeded,payment_intent.payment_failed" --forward-to localhost:8080/api/v1/webhooks/stripe
```

- `--events` は「どの通知を転送するか」の指定です。Stripe CLI のアップデートで必須になりました
- イベント名は必ず `"` で囲んでください（PowerShell だと、囲まないとカンマが消えて動きません）

`Ready!` と出たら成功です。そのとき表示される `whsec_…` を、`backend/.env` に書きます。

```
STRIPE_WEBHOOK_SECRET=whsec_…
```

書いたら Go を再起動してください（Go は起動時に `.env` を読むため）。

- Go で Webhook を試している間は、`stripe listen` を止めないでください（止めると転送も止まります）
- 終わったら Ctrl + C で止めます
- `whsec_…` は人ごと・起動ごとに変わることがあるので、Discord などで共有しないでください

### テストキーの置き場所

| キー                         | 使う場所 | 入れる先                                       |
| ---------------------------- | -------- | ---------------------------------------------- |
| 公開可能キー `pk_test_…`     | フロント | `frontend/.env` の `VITE_STRIPE_PUBLISHABLE_KEY` |
| シークレットキー `sk_test_…` | Go       | `backend/.env` の `STRIPE_SECRET_KEY`            |

`frontend/.env` は `frontend/.env.example` をコピーして作ります。値を変えたら `npm run dev` を起動し直してください。

どちらも Discord の一般チャンネルにあります。GitHub や README には貼らないでください。
本番キー（`pk_live_…` / `sk_live_…`）は使いません。

## シークレットの扱い

キーが漏れる一番多い原因は、コードの穴より「うっかりコミット」です。次を守ってください。

- **秘密の値は `.env` にだけ書く**：`backend/.env`・`frontend/.env` は `.gitignore` で Git に入らないようにしています。`.env.example` には本物の値を書かず、`sk_test_replace_me` のようなダミーにします
- **フロントに秘密の値を置かない**：`VITE_` で始まる値はビルド結果に埋め込まれ、誰でも見られます。フロントに入れてよいのは公開可能キー（`pk_test_…`）と API の URL だけです
- **GitHub（コード・README・Issue・PR）やほかのチャットに貼らない**：キーは Discord の一般チャンネルにだけ置きます
- **本番キー（`pk_live_…` / `sk_live_…`）は使わない**：展示も Stripe のテストモードで行います
- **Render などのデプロイ先**：キーはダッシュボードの環境変数に入れます。リポジトリには入れません
- **コミットの前に確認する**：`git status` で `.env` が出ていないことを見てからコミットします

### 漏らしてしまったら

1. **先にキーを作り直す**：Stripe はダッシュボードの「API キー」でシークレットキーをロール（再発行）、Supabase は Project Settings → API でキーを再発行します。履歴を消すのはそのあとです（push した時点で、もう誰かに見られたと考えます）
2. 新しいキーを、各自の `.env` と Render の環境変数に入れ直します
3. チームに共有します

過去に `.env` をコミットしていないかは、次のコマンドで確かめられます（何も出なければ OK）。

```
git log --all --oneline -- '*.env'
```

### CI のセキュリティチェック

PR を作ると、次が自動で走ります。

- バックエンド：golangci-lint（`backend/.golangci.yml`。gosec でセキュリティの問題も見る）
- フロントエンド：ESLint（`npm run lint`）

ローカルで先に確かめるときは、`backend` で `golangci-lint run`、`frontend` で `npm run lint` を実行します。
