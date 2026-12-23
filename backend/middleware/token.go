package middleware

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/time/rate"
)

// supabaseAudience は、ログイン中のユーザーのトークンの aud。anon キーなど、ユーザーのものでない JWT には付かない
const supabaseAudience = "authenticated"

// SupabaseVerifier は、Supabase Auth のアクセストークン（JWT）を確かめる TokenVerifier
type SupabaseVerifier struct {
	jwks      jwt.Keyfunc // 公開鍵方式（ES256・RS256）の鍵
	jwtSecret []byte      // 古い方式（HS256）の鍵。空なら HS256 のトークンは通さない
	parser    *jwt.Parser
}

// NewSupabaseVerifier は、supabaseURL（https://xxxx.supabase.co など）の公開鍵でトークンを確かめる SupabaseVerifier を返す。
// 公開鍵は起動時に読み、1時間ごとと、知らない鍵のトークンが来たときに読み直す（鍵が入れ替わっても再起動は要らない）。
// 起動時に Supabase につながらなくてもエラーにはしない（つながるようになれば、次のトークンで読み直す）。
// jwtSecret は、古い方式（HS256）の Supabase を使うときだけ渡す
func NewSupabaseVerifier(ctx context.Context, supabaseURL, jwtSecret string) (*SupabaseVerifier, error) {
	jwks, err := keyfunc.NewDefaultOverrideCtx(ctx,
		[]string{supabaseURL + "/auth/v1/.well-known/jwks.json"},
		keyfunc.Override{
			HTTPTimeout: 5 * time.Second,
			// 偽の鍵 ID のトークンを送り続けられても、読み直すのは10秒に1回まで。待たせずにすぐ 401 にする
			RefreshUnknownKID: rate.NewLimiter(rate.Every(10*time.Second), 1),
			RateLimitWaitMax:  time.Second,
		})
	if err != nil {
		return nil, fmt.Errorf("supabase の公開鍵の設定に失敗しました: %w", err)
	}

	// 使ってよい署名の方式を決めておく（alg を none などに書き換えたトークンを通さないため）
	methods := []string{jwt.SigningMethodES256.Alg(), jwt.SigningMethodRS256.Alg()}
	if jwtSecret != "" {
		methods = append(methods, jwt.SigningMethodHS256.Alg())
	}
	return &SupabaseVerifier{
		jwks:      jwks.Keyfunc,
		jwtSecret: []byte(jwtSecret),
		parser: jwt.NewParser(
			jwt.WithValidMethods(methods),
			jwt.WithAudience(supabaseAudience),
			jwt.WithExpirationRequired(), // 期限の無いトークンは通さない（期限切れかどうかはいつも見る）
		),
	}, nil
}

// Verify は、署名・有効期限・aud を確かめ、ユーザー ID（sub）を返す
func (v *SupabaseVerifier) Verify(token string) (string, error) {
	var claims jwt.RegisteredClaims
	if _, err := v.parser.ParseWithClaims(token, &claims, v.key); err != nil {
		return "", err
	}
	if claims.Subject == "" {
		return "", errors.New("token has no sub")
	}
	return claims.Subject, nil
}

// key は、署名の方式に合う鍵を返す。HS256 のときに公開鍵を使うことはない
func (v *SupabaseVerifier) key(t *jwt.Token) (any, error) {
	if t.Method == jwt.SigningMethodHS256 {
		return v.jwtSecret, nil
	}
	return v.jwks(t)
}
