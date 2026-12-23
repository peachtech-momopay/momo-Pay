package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/controllers"
	"backend/models"
	"backend/repositories"
	"backend/services"

	"github.com/gin-gonic/gin"
)

// fakeUsers は profiles の代わり。トークンの文字列をそのままユーザー ID として扱う（"bad" だけは無効）
type fakeUsers struct{}

func (fakeUsers) Verify(token string) (string, error) {
	if token == "bad" {
		return "", errors.New("bad token")
	}
	return token, nil
}

func (fakeUsers) FindByID(_ context.Context, userID string) (*models.User, error) {
	storeID := int64(1)
	switch userID {
	case "staff":
		return &models.User{ID: userID, Role: models.RoleStaff, StoreID: &storeID}, nil
	case "user":
		return &models.User{ID: userID, Role: models.RoleUser}, nil
	}
	return nil, repositories.ErrNotFound
}

func (fakeUsers) PromoteToStaff(context.Context, string, string) (int64, error) { return 1, nil }

// どのルートに認証・スタッフの確認がかかっているかを確かめる。
// DB と Stripe は無いので、通ったリクエストは入力チェックの 400 など、DB に行く前に返るものだけを使う
func TestRoutes_Auth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	registerRoutes(r, routeDeps{
		verifier:  fakeUsers{},
		users:     fakeUsers{},
		auth:      controllers.NewAuthController(services.NewAuthService(fakeUsers{})),
		product:   controllers.NewProductController(services.NewProductService(nil)),
		inventory: controllers.NewInventoryController(services.NewInventoryService(nil)),
		payment:   controllers.NewPaymentController(services.NewPaymentService(nil, nil, nil, "whsec_test")),
	})

	const (
		ok           = http.StatusOK
		badRequest   = http.StatusBadRequest
		unauthorized = http.StatusUnauthorized
		forbidden    = http.StatusForbidden
	)
	tests := []struct {
		method, path, token, body string
		want                      int
	}{
		// 認証なしで届く
		{"GET", "/ping", "", "", ok},
		{"POST", "/api/v1/webhooks/stripe", "", "{}", badRequest}, // 署名が無いので 400（401 ではない）

		// トークンが無い・無効
		{"GET", "/api/v1/me", "", "", unauthorized},
		{"GET", "/api/v1/me", "bad", "", unauthorized},
		{"GET", "/api/v1/products/scan", "", "", unauthorized},
		{"POST", "/api/v1/checkout", "", "{}", unauthorized},
		{"GET", "/api/v1/orders/x", "", "", unauthorized},
		{"POST", "/api/v1/staff/claim", "", "{}", unauthorized},
		{"GET", "/api/v1/staff/products", "", "", unauthorized},
		{"POST", "/api/v1/staff/products", "", "{}", unauthorized},
		{"POST", "/api/v1/staff/stock", "", "{}", unauthorized},

		// 一般ユーザー
		{"GET", "/api/v1/me", "user", "", ok},
		{"GET", "/api/v1/products/scan", "user", "", badRequest},
		{"POST", "/api/v1/staff/claim", "user", `{"invite_code":"x"}`, ok}, // スタッフでなくても呼べる
		{"GET", "/api/v1/staff/products", "user", "", forbidden},
		{"POST", "/api/v1/staff/products", "user", "{}", forbidden},
		{"POST", "/api/v1/staff/stock", "user", "{}", forbidden},

		// スタッフ
		{"POST", "/api/v1/staff/products", "staff", "{}", badRequest},
		{"POST", "/api/v1/staff/stock", "staff", "{}", badRequest},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path+" token="+tt.token, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tt.want {
				t.Errorf("code = %d, want %d（body %s）", w.Code, tt.want, w.Body.String())
			}
		})
	}
}
