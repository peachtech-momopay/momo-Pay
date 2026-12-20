package middleware

import (
	"net/http"
	"net/netip"

	"github.com/gin-gonic/gin"
)

// IPAllowlist は、呼んだ人の IP が allowed のどれにも入っていなければ 403（{"error":"forbidden"}）で止めるミドルウェア（INF-6）。
// allowed が空なら何もしない（ローカル開発や ALLOWED_IPS 未設定のときは今までどおり全部通す）。
// 呼んだ人の IP は c.ClientIP() で取る。偽の X-Forwarded-For ですり抜けられないよう、
// main.go で SetTrustedProxies(nil) と TrustedPlatform（CLIENT_IP_HEADER）を設定しておくこと。
// CORS のヘッダーが 403 にも付くよう、CORS のミドルウェアより後ろで使う
func IPAllowlist(allowed []netip.Prefix) gin.HandlerFunc {
	if len(allowed) == 0 {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		if !ipAllowed(c.ClientIP(), allowed) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

// ipAllowed は ip が allowed のどれかに入っていれば true。読めない IP は false（止める側に倒す）
func ipAllowed(ip string, allowed []netip.Prefix) bool {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	addr = addr.Unmap() // ::ffff:203.0.113.10 のような IPv4 射影アドレスを IPv4 として比べる
	for _, p := range allowed {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}
