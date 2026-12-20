package middleware

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/gin-gonic/gin"
)

// newIPTestRouter は main.go と同じ IP の取り方（プロキシは信用しない・header があればそれを使う）にしたルーター
func newIPTestRouter(t *testing.T, header string, allowed []netip.Prefix) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if err := r.SetTrustedProxies(nil); err != nil {
		t.Fatal(err)
	}
	r.TrustedPlatform = header
	r.GET("/check", IPAllowlist(allowed), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func TestIPAllowlist(t *testing.T) {
	allowed := []netip.Prefix{
		netip.MustParsePrefix("203.0.113.10/32"),
		netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("2001:db8::/32"),
	}

	tests := []struct {
		name       string
		header     string // CLIENT_IP_HEADER
		allowed    []netip.Prefix
		remoteAddr string
		reqHeaders map[string]string
		want       int
	}{
		{"未設定なら全部通る", "", nil, "192.0.2.1:1234", nil, http.StatusOK},
		{"IP が一致すれば通る", "", allowed, "203.0.113.10:1234", nil, http.StatusOK},
		{"CIDR に入っていれば通る", "", allowed, "198.51.100.77:1234", nil, http.StatusOK},
		{"IPv6 の CIDR に入っていれば通る", "", allowed, "[2001:db8::1]:1234", nil, http.StatusOK},
		{"入っていなければ 403", "", allowed, "192.0.2.1:1234", nil, http.StatusForbidden},
		{
			"偽の X-Forwarded-For ではすり抜けられない",
			"", allowed, "192.0.2.1:1234",
			map[string]string{"X-Forwarded-For": "203.0.113.10"},
			http.StatusForbidden,
		},
		{
			"CLIENT_IP_HEADER のヘッダーの IP で判定する",
			"True-Client-IP", allowed, "10.0.0.1:1234",
			map[string]string{"True-Client-IP": "203.0.113.10"},
			http.StatusOK,
		},
		{
			"CLIENT_IP_HEADER を設定していても X-Forwarded-For は見ない",
			"True-Client-IP", allowed, "10.0.0.1:1234",
			map[string]string{"True-Client-IP": "192.0.2.1", "X-Forwarded-For": "203.0.113.10"},
			http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newIPTestRouter(t, tt.header, tt.allowed)
			req := httptest.NewRequest(http.MethodGet, "/check", nil)
			req.RemoteAddr = tt.remoteAddr
			for k, v := range tt.reqHeaders {
				req.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
			if tt.want == http.StatusForbidden && w.Body.String() != `{"error":"forbidden"}` {
				t.Errorf("body = %s", w.Body.String())
			}
		})
	}
}
