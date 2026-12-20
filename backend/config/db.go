package config

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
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

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("DB 接続の設定に失敗しました: %w", err)
	}
	useSimpleProtocolForPooler(cfg, dsn)

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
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

// supabasePoolerTransactionPort は、Supabase の Transaction pooler（Supavisor の transaction モード）のポート
const supabasePoolerTransactionPort = 6543

// useSimpleProtocolForPooler は、Transaction pooler（6543番）につなぐときに、pgx の prepared statement を使わないようにする。
// Transaction pooler は1つの SQL ごとに別の接続に振り分けるので、pgx が既定で作る prepared statement が
// 「見つからない・もうある」エラーになる。DSN に default_query_exec_mode を書いてあれば、その指定を優先する
func useSimpleProtocolForPooler(cfg *pgxpool.Config, dsn string) {
	if cfg.ConnConfig.Port != supabasePoolerTransactionPort {
		return
	}
	if strings.Contains(dsn, "default_query_exec_mode") {
		return
	}
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
}
