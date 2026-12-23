package services

import (
	"context"
	"errors"
	"strings"

	"backend/dto/response"
	"backend/models"
	"backend/repositories"
)

// ErrUserNotFound は、トークンは正しいのに profiles の行が無いこと
// （ログインしたまま db reset した・profiles のトリガーより前に作ったユーザー）。controller はこれを 404 にする
var ErrUserNotFound = errors.New("user not found")

// ErrInvalidInviteCode は、招待コードに一致する店舗が無いこと。controller はこれを 400 にする
var ErrInvalidInviteCode = errors.New("invalid invite code")

type AuthService interface {
	Me(ctx context.Context, userID string) (*response.Me, error)
	ClaimStaff(ctx context.Context, userID, inviteCode string) (*response.ClaimStaff, error)
}

type authService struct {
	userRepo repositories.UserRepository
}

func NewAuthService(userRepo repositories.UserRepository) AuthService {
	return &authService{userRepo: userRepo}
}

// Me は、ログイン中のユーザーの role と店舗を返す
func (s *authService) Me(ctx context.Context, userID string) (*response.Me, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &response.Me{UserID: user.ID, Role: user.Role, StoreID: user.StoreID}, nil
}

// ClaimStaff は、招待コードが正しければ userID の人をその店舗のスタッフにする。
// コードの前後の空白は取る（コピーしたときに付きやすいため）。違えば ErrInvalidInviteCode で、何も変わらない
func (s *authService) ClaimStaff(ctx context.Context, userID, inviteCode string) (*response.ClaimStaff, error) {
	code := strings.TrimSpace(inviteCode)
	if code == "" {
		return nil, ErrInvalidInviteCode
	}
	storeID, err := s.userRepo.PromoteToStaff(ctx, userID, code)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrInvalidInviteCode
	}
	if err != nil {
		return nil, err
	}
	return &response.ClaimStaff{Role: models.RoleStaff, StoreID: storeID}, nil
}
