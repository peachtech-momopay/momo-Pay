package config

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Transaction pooler（6543番）のときだけ simple protocol にし、DSN の指定があればそれを優先すること
func TestUseSimpleProtocolForPooler(t *testing.T) {
	for _, tt := range []struct {
		name string
		dsn  string
		want pgx.QueryExecMode
	}{
		{"ローカル（54322番）はそのまま", "postgresql://postgres:postgres@127.0.0.1:54322/postgres", pgx.QueryExecModeCacheStatement},
		{"Session pooler（5432番）はそのまま", "postgresql://u:p@aws-0-ap-northeast-1.pooler.supabase.com:5432/postgres", pgx.QueryExecModeCacheStatement},
		{"Transaction pooler（6543番）は simple protocol", "postgresql://u:p@aws-0-ap-northeast-1.pooler.supabase.com:6543/postgres", pgx.QueryExecModeSimpleProtocol},
		{"DSN の指定を優先する", "postgresql://u:p@aws-0-ap-northeast-1.pooler.supabase.com:6543/postgres?default_query_exec_mode=exec", pgx.QueryExecModeExec},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := pgxpool.ParseConfig(tt.dsn)
			if err != nil {
				t.Fatal(err)
			}
			useSimpleProtocolForPooler(cfg, tt.dsn)
			if got := cfg.ConnConfig.DefaultQueryExecMode; got != tt.want {
				t.Errorf("mode = %v, want %v", got, tt.want)
			}
		})
	}
}
