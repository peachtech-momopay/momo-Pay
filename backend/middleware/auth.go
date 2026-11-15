package middleware

import "github.com/gin-gonic/gin"

// context のキー名はここだけに書く。ハンドラは UserID / StoreID から取り出す
const (
	keyUserID  = "user_id"
	keyStoreID = "store_id"
)

// DevAuth は BE-2（本物の認証）ができるまでの仮のミドルウェア。
// どのリクエストも、開発用ユーザーと店舗が呼んだことにして context に入れる。
// storeID を int64 にしているのは、StoreID の c.GetInt64 が int64 で入れた値しか取れないため。
func DevAuth(userID string, storeID int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(keyUserID, userID)
		c.Set(keyStoreID, storeID)
		c.Next()
	}
}

// UserID は呼んだ人の user_id（profiles.id）を返す。入っていなければ ""
func UserID(c *gin.Context) string {
	return c.GetString(keyUserID)
}

// StoreID は呼んだ人の店舗の id を返す。入っていなければ 0
func StoreID(c *gin.Context) int64 {
	return c.GetInt64(keyStoreID)
}
