# momo-Pay

## Stripeのつなげ方

Stripe CLI をインストールするために、Stripe のサイトにアクセスして、
各自の環境（Linux, Win, Mac）へのコマンドを選択してください。
https://docs.stripe.com/stripe-cli/install
どのフォルダで打っても問題ありません。

インストールが完了したら、VSCode を一旦消して、開き直して、新しいターミナルを開いてください。

```
stripe --version
```

でバージョンが出れば成功です！
でなければ、環境変数に追加することを考慮してください。
stripe が見つからないと言われたら、npm prefix -g で出るフォルダが PATH に入ってるか確認してください。

自分たちのプロジェクトを開いて、stripe login と入れて、
出てきたとおりにサイトに飛びます。
この時、ログインするアカウントはモモPayのGoogleアカウントです。
パスワードやアドレスについては、Discordの一般のところで共有した通りです。

その後、環境を選ぶ画面が出てくるはずです。
そこでは、「MomoPayサンドボックス」を選んでください。

恐らく同じコードが確認できると思うので、そのままログインをしましょう。

```
stripe listen --events "payment_intent.succeeded,payment_intent.payment_failed" --forward-to localhost:8080/api/v1/webhooks/stripe
```

を貼って、特に Error もなく、Ready! と出てきたら成功です。
