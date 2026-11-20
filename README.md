# momo-Pay

## 保存時の自動フォーマット

VS Code で保存（Ctrl+S / Cmd+S）すると、コードが自動で整形されます。誰が書いても同じ形になるので、インデントやクォートの違いでレビューの差分が増えません。

- フロント（`.ts` `.tsx` `.css` など）：Prettier
- バックエンド（`.go`）：gofmt

### はじめにやること

1. リポジトリを VS Code で開くと、右下に「おすすめの拡張機能をインストールしますか？」と出るので、インストールする
   - 出なかったら、拡張機能の画面の検索欄に `@recommended` と入れると一覧が出ます（Prettier・Go・EditorConfig）
2. フロントの依存関係を入れる（全員が同じバージョンの Prettier を使うため）

```
cd frontend
npm install
```

3. Go の拡張機能が「gopls などのツールをインストールしますか？」と聞いてきたら、Install All を選ぶ

設定は `.vscode/settings.json` に入っているので、自分で設定する必要はありません。

### コマンドで整形・チェックする

```
cd frontend
npm run format        # 全部を整形する
npm run format:check  # 整形されているかチェックだけする（CI と同じ）
```

Go は `cd backend` → `gofmt -l .` で、整形されていないファイルが出ます（何も出なければ OK）。

### うまくいかないとき

- 保存しても整形されない：右下のステータスバーで `Prettier` をクリックすると、ログが見られます。`frontend` で `npm install` が済んでいるかを確認してください
- pull で「untracked working tree files would be overwritten」と出る：自分で作った `.vscode/settings.json` が残っています。中身を控えてから消して、もう一度 pull してください（自分だけの設定はユーザー設定（Ctrl+, / Cmd+,）に書きます）
- Windows で `gofmt -l .` が全部のファイルを出す：作業ツリーの改行コードが CRLF のままです。自分の変更をコミットか stash してから、次のコマンドで LF に入れ直してください

```
git rm -r --cached -q .
git reset --hard
```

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
- 開発用の固定ユーザー（下で説明します）

自分で作ったユーザーも消えるので、reset したらデモアカウントを作り直してください。

### デモアカウントを作る

サインアップ画面はまだないので、ログインに使うアカウントは Studio で作ります。

1. Studio（http://127.0.0.1:54323）を開き、Authentication → Users → Add user → Create new user を選ぶ
2. メールに `demo-user@example.com`、パスワードに好きな値（ローカル専用）を入れ、**Auto Confirm User にチェックを入れて**作る
3. 同じ手順で `demo-staff@example.com` を作る
4. SQL Editor で次を実行し、demo-staff をスタッフにする

```sql
update public.profiles
set role = 'staff', store_id = 1
where id = (select id from auth.users where email = 'demo-staff@example.com');
```

profiles の行はユーザーを作ったときに DB のトリガーで自動的にできる（role は user）ので、自分で作る必要はありません。
Table Editor で profiles を開くと確認できます。

### 開発用の固定ユーザー

`db reset` で、id が `00000000-0000-0000-0000-00000000d001`（`dev-user@example.com`）のユーザーが入ります。
パスワードがないのでログインには使えません。ログイン機能ができるまで、Go で「ログイン中のユーザー」の代わりに使います（BE-2a）。

### うまくいかないとき

- Studio でユーザーを削除できない：先に profiles の行を削除してください（profiles はユーザーと一緒に消えない設定にしているため）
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

| キー                     | 使う場所 | 入れる先                                                   |
| ------------------------ | -------- | ---------------------------------------------------------- | --- | ---------------------------- | --- | ------------------------------------- |
| 公開可能キー `pk_test_…` | フロント | `VITE_STRIPE_PUBLISHABLE_KEY`（置き場所は FE-13 で決める） |     | シークレットキー `sk_test_…` | Go  | `backend/.env` の `STRIPE_SECRET_KEY` |

どちらも Discord の一般チャンネルにあります。GitHub や README には貼らないでください。
本番キー（`pk_live_…` / `sk_live_…`）は使いません。
