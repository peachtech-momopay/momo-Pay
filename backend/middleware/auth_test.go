package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/models"
	"backend/repositories"

	"github.com/gin-gonic/gin"
)

const testUserID = "00000000-0000-0000-0000-00000000d001"

// fakeVerifier は "good" だけを正しいトークンとして扱う
type fakeVerifier struct{}

func (fakeVerifier) Verify(token string) (string, error) {
	if token == "good" {
		return testUserID, nil
	}
	return "", errors.New("bad token")
}

func TestAuth(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		wantCode int
	}{
		{"正しいトークンなら通す", "Bearer good", http.StatusOK},
		{"ヘッダーが無ければ 401", "", http.StatusUnauthorized},
		{"Bearer が無ければ 401", "good", http.StatusUnauthorized},
		{"トークンが空なら 401", "Bearer ", http.StatusUnauthorized},
		{"確かめられないトークンは 401", "Bearer bad", http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()
			called := false
			r.GET("/check", Auth(fakeVerifier{}), func(c *gin.Context) {
				called = true
				if UserID(c) != testUserID {
					t.Errorf("UserID = %q, want %q", UserID(c), testUserID)
				}
				if StoreID(c) != 0 {
					t.Errorf("StoreID = %d, want 0（RequireStaff を通っていない）", StoreID(c))
				}
			})
			req := httptest.NewRequest(http.MethodGet, "/check", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", w.Code, tt.wantCode)
			}
			if called != (tt.wantCode == http.StatusOK) {
				t.Errorf("ハンドラが呼ばれた = %v", called)
			}
			if w.Code == http.StatusUnauthorized && w.Body.String() != `{"error":"unauthorized"}` {
				t.Errorf("body = %s", w.Body.String())
			}
		})
	}
}

type fakeUserFinder struct {
	user *models.User
	err  error
}

func (f fakeUserFinder) FindByID(context.Context, string) (*models.User, error) {
	return f.user, f.err
}

func TestRequireStaff(t *testing.T) {
	storeID := int64(3)
	tests := []struct {
		name     string
		users    fakeUserFinder
		wantCode int
	}{
		{"スタッフは通す", fakeUserFinder{user: &models.User{Role: "staff", StoreID: &storeID}}, http.StatusOK},
		{"一般ユーザーは 403", fakeUserFinder{user: &models.User{Role: "user"}}, http.StatusForbidden},
		{"店舗の無いスタッフは 403", fakeUserFinder{user: &models.User{Role: "staff"}}, http.StatusForbidden},
		{"profiles の行が無ければ 403", fakeUserFinder{err: repositories.ErrNotFound}, http.StatusForbidden},
		{"DB のエラーは 500（通さない）", fakeUserFinder{err: errors.New("connection refused")}, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()
			called := false
			r.GET("/check", RequireStaff(tt.users), func(c *gin.Context) {
				called = true
				if StoreID(c) != storeID {
					t.Errorf("StoreID = %d, want %d", StoreID(c), storeID)
				}
			})
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/check", nil))
			if w.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", w.Code, tt.wantCode)
			}
			if called != (tt.wantCode == http.StatusOK) {
				t.Errorf("ハンドラが呼ばれた = %v", called)
			}
		})
	}
}
