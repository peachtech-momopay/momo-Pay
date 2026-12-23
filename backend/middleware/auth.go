package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"backend/models"
	"backend/repositories"

	"github.com/gin-gonic/gin"
)

// context のキー名はここだけに書く。ハンドラは UserID / StoreID から取り出す
const (
	keyUserID  = "user_id"
	keyStoreID = "store_id"
)

// TokenVerifier は、アクセストークンを確かめてユーザー ID を返す。本物は SupabaseVerifier
type TokenVerifier interface {
	Verify(token string) (userID string, err error)
}

// UserFinder は、ユーザーの role と店舗を読む。本物は repositories.UserRepository
type UserFinder interface {
	FindByID(ctx context.Context, userID string) (*models.User, error)
}

// Auth は、Authorization: Bearer <Supabase のアクセストークン> を確かめ、user_id を context に入れるミドルウェア。
// トークンが無い・偽物・期限切れなら 401（{"error":"unauthorized"}）
func Auth(v TokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		userID, err := v.Verify(token)
		if err != nil {
			// SUPABASE_URL の設定ミスでもここに来るので、理由をログに残す（トークンそのものは出さない）
			log.Printf("auth: トークンを確かめられない: %q", err.Error())
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		SetUserID(c, userID)
		c.Next()
	}
}

// RequireStaff は、スタッフだけを通し、店舗の id を context に入れるミドルウェア。Auth の後ろで使う。
// role は必ず profiles から読む（JWT の中の role は "authenticated" で、ももPay の staff/user とは別物）。
// スタッフでなければ 403（{"error":"forbidden"}）
func RequireStaff(users UserFinder) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := users.FindByID(c.Request.Context(), UserID(c))
		if err != nil && !errors.Is(err, repositories.ErrNotFound) {
			log.Printf("RequireStaff: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
			return
		}
		if err != nil || user.Role != models.RoleStaff || user.StoreID == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		SetStoreID(c, *user.StoreID)
		c.Next()
	}
}

// SetUserID は、呼んだ人の user_id を context に入れる。使うのは Auth と、ハンドラのテストだけ
func SetUserID(c *gin.Context, userID string) {
	c.Set(keyUserID, userID)
}

// SetStoreID は、呼んだ人の店舗の id を context に入れる。使うのは RequireStaff と、ハンドラのテストだけ
func SetStoreID(c *gin.Context, storeID int64) {
	c.Set(keyStoreID, storeID)
}

// UserID は呼んだ人の user_id（profiles.id）を返す。入っていなければ ""
func UserID(c *gin.Context) string {
	return c.GetString(keyUserID)
}

// StoreID は呼んだスタッフの店舗の id を返す。RequireStaff を通っていなければ 0
func StoreID(c *gin.Context) int64 {
	return c.GetInt64(keyStoreID)
}
