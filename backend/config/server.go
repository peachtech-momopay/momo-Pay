package config

import (
	"os"
	"strings"
)

// defaultAllowedOrigin は ALLOWED_ORIGINS が未設定のときに許可するオリジン（Vite の開発サーバー）
const defaultAllowedOrigin = "http://localhost:5173"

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
