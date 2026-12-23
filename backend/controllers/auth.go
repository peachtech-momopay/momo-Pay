package controllers

import (
	"errors"
	"log"
	"net/http"

	"backend/dto/request"
	"backend/middleware"
	"backend/services"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	service services.AuthService
}

func NewAuthController(service services.AuthService) *AuthController {
	return &AuthController{service: service}
}

// Me は GET /me。ログイン中のユーザーの role と店舗を返す（docs/api.md）
func (ctrl *AuthController) Me(c *gin.Context) {
	me, err := ctrl.service.Me(c.Request.Context(), middleware.UserID(c))
	switch {
	case err == nil:
		c.JSON(http.StatusOK, me)
	case errors.Is(err, services.ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		log.Printf("GET /me: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// ClaimStaff は POST /staff/claim。招待コードが正しければ、呼んだ人をスタッフにする（docs/api.md）。
// 招待コードは、エラーメッセージにもログにも出さない
func (ctrl *AuthController) ClaimStaff(c *gin.Context) {
	var req request.ClaimStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invite_code is required"})
		return
	}

	res, err := ctrl.service.ClaimStaff(c.Request.Context(), middleware.UserID(c), req.InviteCode)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, res)
	case errors.Is(err, services.ErrInvalidInviteCode):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		log.Printf("POST /staff/claim: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
