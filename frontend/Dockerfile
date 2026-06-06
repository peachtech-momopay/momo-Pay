# 1. Node.jsが入った公式の「土台（イメージ）」をインターネットから持ってくる
FROM node:20-alpine

# 2. コンテナ内の作業部屋を決定
WORKDIR /app

# 3. 依存関係の定義ファイルをコピーしてインストール
COPY package*.json ./
RUN npm install

# 4. 残りのソースコードをコンテナにコピー
COPY . .

# 5. Viteの開発サーバーが使うポートを開放
EXPOSE 5173

# 6. 起動コマンド
CMD ["npm", "run", "dev", "--", "--host"]