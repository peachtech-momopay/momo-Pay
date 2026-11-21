package config

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// LoadEnv は .env があれば読み込む（本番などで環境変数を直接渡す場合は無くてもよい）
func LoadEnv() {
	_ = godotenv.Load()
}

// NewDB は DATABASE_URL の Postgres（Supabase）に接続し、接続プールを返す
func NewDB(ctx context.Context) (*pgxpool.Pool, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, errors.New("DATABASE_URL が設定されていません")
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("DB 接続の設定に失敗しました: %w", err)
	}

	// 起動時に実際につながるか確かめる
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("DB に接続できません: %w", err)
	}

	return pool, nil
}
