package services

import (
	"context"
	"errors"
	"testing"

	"backend/models"
	"backend/repositories"
)

// fakeUserRepo は profiles の DB の代わり。決めた値を返し、受け取った引数を覚える
type fakeUserRepo struct {
	user    *models.User
	storeID int64
	err     error

	promoteCalled bool
	gotUserID     string
	gotCode       string
}

func (f *fakeUserRepo) FindByID(_ context.Context, userID string) (*models.User, error) {
	f.gotUserID = userID
	return f.user, f.err
}

func (f *fakeUserRepo) PromoteToStaff(_ context.Context, userID, inviteCode string) (int64, error) {
	f.promoteCalled = true
	f.gotUserID = userID
	f.gotCode = inviteCode
	return f.storeID, f.err
}

func TestMe(t *testing.T) {
	storeID := int64(1)
	dbErr := errors.New("connection refused")

	t.Run("role と store_id を返す", func(t *testing.T) {
		repo := &fakeUserRepo{user: &models.User{ID: testUserID, Role: models.RoleStaff, StoreID: &storeID}}
		got, err := NewAuthService(repo).Me(context.Background(), testUserID)
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if got.UserID != testUserID || got.Role != "staff" || got.StoreID == nil || *got.StoreID != 1 {
			t.Errorf("got = %+v", got)
		}
	})
	t.Run("行が無ければ ErrUserNotFound", func(t *testing.T) {
		_, err := NewAuthService(&fakeUserRepo{err: repositories.ErrNotFound}).Me(context.Background(), testUserID)
		if !errors.Is(err, ErrUserNotFound) {
			t.Errorf("err = %v, want ErrUserNotFound", err)
		}
	})
	t.Run("DB のエラーはそのまま返す", func(t *testing.T) {
		_, err := NewAuthService(&fakeUserRepo{err: dbErr}).Me(context.Background(), testUserID)
		if !errors.Is(err, dbErr) {
			t.Errorf("err = %v, want %v", err, dbErr)
		}
	})
}

func TestClaimStaff(t *testing.T) {
	dbErr := errors.New("connection refused")

	t.Run("前後の空白を取って照合し、店舗を返す", func(t *testing.T) {
		repo := &fakeUserRepo{storeID: 1}
		got, err := NewAuthService(repo).ClaimStaff(context.Background(), testUserID, " local-dev-code\n")
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if got.Role != "staff" || got.StoreID != 1 {
			t.Errorf("got = %+v, want staff / 1", got)
		}
		if repo.gotUserID != testUserID || repo.gotCode != "local-dev-code" {
			t.Errorf("PromoteToStaff(%q, %q)", repo.gotUserID, repo.gotCode)
		}
	})
	t.Run("空白だけのコードは DB に聞かずに弾く", func(t *testing.T) {
		repo := &fakeUserRepo{}
		_, err := NewAuthService(repo).ClaimStaff(context.Background(), testUserID, "  ")
		if !errors.Is(err, ErrInvalidInviteCode) || repo.promoteCalled {
			t.Errorf("err = %v, promoteCalled = %v", err, repo.promoteCalled)
		}
	})
	t.Run("一致する店舗が無ければ ErrInvalidInviteCode", func(t *testing.T) {
		_, err := NewAuthService(&fakeUserRepo{err: repositories.ErrNotFound}).ClaimStaff(context.Background(), testUserID, "wrong")
		if !errors.Is(err, ErrInvalidInviteCode) {
			t.Errorf("err = %v, want ErrInvalidInviteCode", err)
		}
	})
	t.Run("DB のエラーはそのまま返す", func(t *testing.T) {
		_, err := NewAuthService(&fakeUserRepo{err: dbErr}).ClaimStaff(context.Background(), testUserID, "code")
		if !errors.Is(err, dbErr) {
			t.Errorf("err = %v, want %v", err, dbErr)
		}
	})
}
