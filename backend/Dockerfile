# 1. Goが入った公式の「土台（イメージ）」をインターネットから持ってくる
FROM golang:1.26-alpine

# 2. コンテナ内の作業部屋を決定
WORKDIR /app

# 3. モジュール管理ファイルをコピーしてダウンロード
COPY go.mod go.sum ./
RUN apk add --no-cache git ca-certificates && update-ca-certificates && go mod download

# 4. 残りのソースコードをコンテナにコピー
COPY . .

# 5. ホットリロード（コード変更を即反映）のために「Air」というツールを入れると便利です
RUN go install github.com/air-verse/air@latest

# 6. Ginが使うポートを開放
EXPOSE 8080

# 7. Airを使って起動（なければ CMD ["go", "run", "main.go"]）
CMD ["air", "-c", ".air.toml"]