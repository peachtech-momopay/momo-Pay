package controllers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/dto/response"
	"backend/middleware"
	"backend/services"

	"github.com/gin-gonic/gin"
)

const testUserID = "00000000-0000-0000-0000-00000000d001"

// loginAs は認証ミドルウェアの代わり。userID の人（店舗 storeID のスタッフ）が呼んだことにする
func loginAs(userID string, storeID int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		middleware.SetUserID(c, userID)
		middleware.SetStoreID(c, storeID)
	}
}

// fakeAuthService は service の代わり。決めた値を返し、受け取った引数を覚える
type fakeAuthService struct {
	me    *response.Me
	claim *response.ClaimStaff
	err   error

	called    bool
	gotUserID string
	gotCode   string
}

func (f *fakeAuthService) Me(_ context.Context, userID string) (*response.Me, error) {
	f.called = true
	f.gotUserID = userID
	return f.me, f.err
}

func (f *fakeAuthService) ClaimStaff(_ context.Context, userID, inviteCode string) (*response.ClaimStaff, error) {
	f.called = true
	f.gotUserID = userID
	f.gotCode = inviteCode
	return f.claim, f.err
}

func serveAuth(svc services.AuthService, method, path, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	ctrl := NewAuthController(svc)
	r.GET("/me", loginAs(testUserID, 0), ctrl.Me)
	r.POST("/staff/claim", loginAs(testUserID, 0), ctrl.ClaimStaff)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestMe(t *testing.T) {
	storeID := int64(1)
	tests := []struct {
		name     string
		svc      *fakeAuthService
		wantCode int
		wantBody string
	}{
		{
			name:     "スタッフは store_id も返す",
			svc:      &fakeAuthService{me: &response.Me{UserID: testUserID, Role: "staff", StoreID: &storeID}},
			wantCode: http.StatusOK,
			wantBody: `{"user_id":"` + testUserID + `","role":"staff","store_id":1}`,
		},
		{
			name:     "一般ユーザーは store_id が null",
			svc:      &fakeAuthService{me: &response.Me{UserID: testUserID, Role: "user"}},
			wantCode: http.StatusOK,
			wantBody: `{"user_id":"` + testUserID + `","role":"user","store_id":null}`,
		},
		{
			name:     "profiles の行が無ければ 404",
			svc:      &fakeAuthService{err: services.ErrUserNotFound},
			wantCode: http.StatusNotFound,
			wantBody: `{"error":"user not found"}`,
		},
		{
			name:     "DB のエラーは 500 で、中身は見せない",
			svc:      &fakeAuthService{err: errors.New("connection refused")},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"error":"internal server error"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serveAuth(tt.svc, http.MethodGet, "/me", "")
			if w.Code != tt.wantCode || w.Body.String() != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", w.Code, w.Body.String(), tt.wantCode, tt.wantBody)
			}
			if tt.svc.gotUserID != testUserID {
				t.Errorf("userID = %q, want %q（ミドルウェアのユーザー）", tt.svc.gotUserID, testUserID)
			}
		})
	}
}

func TestClaimStaff(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		svc        *fakeAuthService
		wantCode   int
		wantBody   string
		wantCalled bool
	}{
		{
			name:       "正しいコードなら role と store_id を返す",
			body:       `{"invite_code":"local-dev-code"}`,
			svc:        &fakeAuthService{claim: &response.ClaimStaff{Role: "staff", StoreID: 1}},
			wantCode:   http.StatusOK,
			wantBody:   `{"role":"staff","store_id":1}`,
			wantCalled: true,
		},
		{
			name:       "違うコードは 400 で、コードは返さない",
			body:       `{"invite_code":"local-dev-code"}`,
			svc:        &fakeAuthService{err: services.ErrInvalidInviteCode},
			wantCode:   http.StatusBadRequest,
			wantBody:   `{"error":"invalid invite code"}`,
			wantCalled: true,
		},
		{
			name:     "コードが無ければ 400 で、service は呼ばない",
			body:     `{}`,
			svc:      &fakeAuthService{},
			wantCode: http.StatusBadRequest,
			wantBody: `{"error":"invite_code is required"}`,
		},
		{
			name:       "DB のエラーは 500 で、中身は見せない",
			body:       `{"invite_code":"local-dev-code"}`,
			svc:        &fakeAuthService{err: errors.New("connection refused")},
			wantCode:   http.StatusInternalServerError,
			wantBody:   `{"error":"internal server error"}`,
			wantCalled: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serveAuth(tt.svc, http.MethodPost, "/staff/claim", tt.body)
			if w.Code != tt.wantCode || w.Body.String() != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", w.Code, w.Body.String(), tt.wantCode, tt.wantBody)
			}
			if tt.svc.called != tt.wantCalled {
				t.Errorf("service が呼ばれた = %v, want %v", tt.svc.called, tt.wantCalled)
			}
			if tt.wantCalled && (tt.svc.gotUserID != testUserID || tt.svc.gotCode != "local-dev-code") {
				t.Errorf("service に渡した値 = (%q, %q)", tt.svc.gotUserID, tt.svc.gotCode)
			}
		})
	}
}
