package middleware

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "test-secret-with-at-least-32-characters"

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// jwksJSON は、Supabase の /auth/v1/.well-known/jwks.json の形で公開鍵を返す
func jwksJSON(t *testing.T, kid string, key *ecdsa.PrivateKey) []byte {
	t.Helper()
	point, err := key.PublicKey.Bytes() // 0x04 || X（32バイト）|| Y（32バイト）
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding
	body, err := json.Marshal(map[string]any{"keys": []map[string]any{{
		"kty": "EC", "crv": "P-256", "alg": "ES256", "use": "sig", "kid": kid,
		"x": b64.EncodeToString(point[1:33]), "y": b64.EncodeToString(point[33:]),
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// newJWKSServer は Supabase の代わり。body の公開鍵を返す（途中で入れ替えられる）
func newJWKSServer(t *testing.T, body *atomic.Pointer[[]byte]) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/v1/.well-known/jwks.json" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(*body.Load())
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newTestVerifier(t *testing.T, url, secret string) *SupabaseVerifier {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	v, err := NewSupabaseVerifier(ctx, url, secret)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func validClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"sub": testUserID, "aud": "authenticated", "role": "authenticated",
		"exp": time.Now().Add(time.Hour).Unix(),
	}
}

func sign(t *testing.T, method jwt.SigningMethod, kid string, key any, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(method, claims)
	if kid != "" {
		token.Header["kid"] = kid
	}
	s, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSupabaseVerifier(t *testing.T) {
	key := newKey(t)
	jwks := jwksJSON(t, "k1", key)
	var body atomic.Pointer[[]byte]
	body.Store(&jwks)
	srv := newJWKSServer(t, &body)

	with := func(k string, v any) jwt.MapClaims {
		c := validClaims()
		if v == nil {
			delete(c, k)
		} else {
			c[k] = v
		}
		return c
	}
	es := func(c jwt.MapClaims) string { return sign(t, jwt.SigningMethodES256, "k1", key, c) }
	hs := func(secret string) string {
		return sign(t, jwt.SigningMethodHS256, "", []byte(secret), validClaims())
	}

	tests := []struct {
		name   string
		secret string // SUPABASE_JWT_SECRET
		token  string
		wantOK bool
	}{
		{"公開鍵方式の正しいトークン", "", es(validClaims()), true},
		{"期限切れ", "", es(with("exp", time.Now().Add(-time.Minute).Unix())), false},
		{"期限が無い", "", es(with("exp", nil)), false},
		{"aud が違う", "", es(with("aud", "anon")), false},
		{"aud が無い（anon キーなど）", "", es(with("aud", nil)), false},
		{"sub が無い", "", es(with("sub", nil)), false},
		{"ほかの鍵で署名（鍵 ID は本物）", "", sign(t, jwt.SigningMethodES256, "k1", newKey(t), validClaims()), false},
		{"alg が none", "", sign(t, jwt.SigningMethodNone, "k1", jwt.UnsafeAllowNoneSignatureType, validClaims()), false},
		{"JWT でない文字列", "", "not-a-jwt", false},
		{"HS256 は、Secret が未設定なら通さない", "", hs(testJWTSecret), false},
		{"HS256 で空の Secret で署名しても通さない", "", hs(""), false},
		{"HS256 は、Secret が合えば通す", testJWTSecret, hs(testJWTSecret), true},
		{"HS256 で Secret が違う", testJWTSecret, hs("another-secret-with-at-least-32-chars"), false},
		{"公開鍵を HS256 の Secret にした偽物", testJWTSecret, sign(t, jwt.SigningMethodHS256, "k1", jwks, validClaims()), false},
		{"Secret を設定しても、公開鍵方式は通る", testJWTSecret, es(validClaims()), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newTestVerifier(t, srv.URL, tt.secret).Verify(tt.token)
			if (err == nil) != tt.wantOK {
				t.Fatalf("err = %v, wantOK %v", err, tt.wantOK)
			}
			if tt.wantOK && got != testUserID {
				t.Errorf("userID = %q, want %q", got, testUserID)
			}
			if !tt.wantOK && got != "" {
				t.Errorf("エラーなのに userID = %q", got)
			}
		})
	}
}

// 鍵が入れ替わっても（起動時に読めなかったときも同じ）、再起動せずに新しい鍵を読み直すこと
func TestSupabaseVerifier_KeyRotation(t *testing.T) {
	empty := []byte(`{"keys":[]}`)
	var body atomic.Pointer[[]byte]
	body.Store(&empty)
	v := newTestVerifier(t, newJWKSServer(t, &body).URL, "")

	key := newKey(t)
	rotated := jwksJSON(t, "k2", key)
	body.Store(&rotated)

	if _, err := v.Verify(sign(t, jwt.SigningMethodES256, "k2", key, validClaims())); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
	// 知らない鍵 ID が続いても、読み直しの順番を待たずにすぐ断る
	start := time.Now()
	if _, err := v.Verify(sign(t, jwt.SigningMethodES256, "unknown", newKey(t), validClaims())); err == nil {
		t.Error("知らない鍵のトークンが通った")
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("断るまで %v かかった", d)
	}
}
