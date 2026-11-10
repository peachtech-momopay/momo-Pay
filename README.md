# momo-Pay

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

| キー                     | 使う場所 | 入れる先                                                   |
| ------------------------ | -------- | ---------------------------------------------------------- | --- | ---------------------------- | --- | ------------------------------------- |
| 公開可能キー `pk_test_…` | フロント | `VITE_STRIPE_PUBLISHABLE_KEY`（置き場所は FE-13 で決める） |     | シークレットキー `sk_test_…` | Go  | `backend/.env` の `STRIPE_SECRET_KEY` |

どちらも Discord の一般チャンネルにあります。GitHub や README には貼らないでください。
本番キー（`pk_live_…` / `sk_live_…`）は使いません。
