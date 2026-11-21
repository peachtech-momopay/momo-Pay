package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

const testUserID = "00000000-0000-0000-0000-00000000d001"

// DevAuth を通ったハンドラで、UserID / StoreID から開発用ユーザーと店舗が取れること
func TestDevAuth_SetsUserAndStore(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	var gotUserID string
	var gotStoreID int64
	r.GET("/check", DevAuth(testUserID, 1), func(c *gin.Context) {
		gotUserID = UserID(c)
		gotStoreID = StoreID(c)
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/check", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if gotUserID != testUserID {
		t.Errorf("UserID = %q, want %q", gotUserID, testUserID)
	}
	if gotStoreID != 1 {
		t.Errorf("StoreID = %d, want 1", gotStoreID)
	}
}

// DevAuth を通っていないルートでは、空の値（"" と 0）になること
func TestUserIDStoreID_WithoutDevAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	var gotUserID string
	var gotStoreID int64
	r.GET("/public", func(c *gin.Context) {
		gotUserID = UserID(c)
		gotStoreID = StoreID(c)
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/public", nil))

	if gotUserID != "" {
		t.Errorf("UserID = %q, want empty", gotUserID)
	}
	if gotStoreID != 0 {
		t.Errorf("StoreID = %d, want 0", gotStoreID)
	}
}
