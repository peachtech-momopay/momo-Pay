package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"strings"
)

const (
	// defaultAllowedOrigin は ALLOWED_ORIGINS が未設定のときに許可するオリジン（Vite の開発サーバー）
	defaultAllowedOrigin = "http://localhost:5173"
	// defaultPort は PORT が未設定のときに待ち受けるポート
	defaultPort = "8080"
)

// Port は Go が待ち受けるポートを返す。PORT を読み、未設定・空なら 8080。
// Render などのデプロイ先は PORT で待ち受けるポートを指定してくるので、それに合わせる
func Port() string {
	if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
		return p
	}
	return defaultPort
}

// AllowedOrigins は、ブラウザから API を呼んでよいフロントのオリジン（CORS）を返す。
// ALLOWED_ORIGINS をカンマ区切りで読み、前後の空白と末尾の / は外す（ブラウザが送る Origin には / が付かないため）。
// 未設定・空なら http://localhost:5173 だけを返す
func AllowedOrigins() []string {
	var origins []string
	for _, o := range strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",") {
		o = strings.TrimSuffix(strings.TrimSpace(o), "/")
		if o != "" {
			origins = append(origins, o)
		}
	}
	if len(origins) == 0 {
		return []string{defaultAllowedOrigin}
	}
	return origins
}

// AllowedIPs は、API を呼んでよい IP の一覧（INF-6）を返す。
// ALLOWED_IPS をカンマ区切りで読む。203.0.113.10 のような IP も 203.0.113.0/24 のような CIDR も書ける（IPv6 も可）。
// 未設定・空なら nil を返す（IP では止めない）。読めない値があればエラーにする（書き間違いで全部通してしまわないように）
func AllowedIPs() ([]netip.Prefix, error) {
	var prefixes []netip.Prefix
	for _, s := range strings.Split(os.Getenv("ALLOWED_IPS"), ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if strings.Contains(s, "/") {
			p, err := netip.ParsePrefix(s)
			if err != nil {
				return nil, fmt.Errorf("ALLOWED_IPS の %q を CIDR として読めません: %w", s, err)
			}
			prefixes = append(prefixes, p.Masked())
			continue
		}
		addr, err := netip.ParseAddr(s)
		if err != nil {
			return nil, fmt.Errorf("ALLOWED_IPS の %q を IP として読めません: %w", s, err)
		}
		addr = addr.Unmap()
		prefixes = append(prefixes, netip.PrefixFrom(addr, addr.BitLen()))
	}
	return prefixes, nil
}

// ClientIPHeader は、呼んだ人の本当の IP が入っているヘッダー名（CLIENT_IP_HEADER）を返す。
// デプロイ先のプロキシが自分で書き込むヘッダー（Render なら True-Client-IP など）を指定する。
// 未設定なら ""（ヘッダーは信用せず、TCP の接続元の IP を使う）
func ClientIPHeader() string {
	return strings.TrimSpace(os.Getenv("CLIENT_IP_HEADER"))
}

// minJWTSecretLength は SUPABASE_JWT_SECRET の長さの下限（Supabase の JWT Secret は32文字以上）
const minJWTSecretLength = 32

// SupabaseURL は、Supabase の URL（SUPABASE_URL）を返す。ログインのトークンを確かめる公開鍵を読むのに使う。
// 末尾の / は外す。未設定・http(s) の URL でないときはエラー（どのトークンも確かめられないので、起動時に止める）
func SupabaseURL() (string, error) {
	s := strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/")
	if s == "" {
		return "", errors.New("SUPABASE_URL が未設定です（ローカルは http://127.0.0.1:54321）")
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("SUPABASE_URL の %q を URL として読めません", s)
	}
	return s, nil
}

// SupabaseJWTSecret は、古い方式（HS256）のトークンを確かめる鍵（SUPABASE_JWT_SECRET）を返す。
// 未設定なら ""（公開鍵方式だけを使う）。短い値はエラーにする（推測されると誰にでもなりすませるため）
func SupabaseJWTSecret() (string, error) {
	s := strings.TrimSpace(os.Getenv("SUPABASE_JWT_SECRET"))
	if s != "" && len(s) < minJWTSecretLength {
		return "", fmt.Errorf("SUPABASE_JWT_SECRET が短すぎます（%d文字以上）。公開鍵方式なら空にしてください", minJWTSecretLength)
	}
	return s, nil
}
