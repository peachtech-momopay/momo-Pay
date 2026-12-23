package repositories

import (
	"context"
	"errors"

	"backend/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepository は profiles とやり取りする
type UserRepository interface {
	FindByID(ctx context.Context, userID string) (*models.User, error)
	PromoteToStaff(ctx context.Context, userID, inviteCode string) (int64, error)
}

type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &userRepository{db: db}
}

// FindByID は、ユーザーを1件返す。要る列（id・role・store_id）だけを読む。無ければ ErrNotFound
func (r *userRepository) FindByID(ctx context.Context, userID string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(ctx,
		`SELECT id, role, store_id
		 FROM public.profiles
		 WHERE id = $1`,
		userID,
	).Scan(&u.ID, &u.Role, &u.StoreID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// PromoteToStaff は、招待コードが一致する店舗のスタッフにして、その店舗の id を返す。
// 照合と更新を1つの SQL で行う。コードが違う（一致する店舗が無い）ときは何も変わらず ErrNotFound。
// すでにその店舗のスタッフなら、同じ値で上書きするだけで結果は変わらない
func (r *userRepository) PromoteToStaff(ctx context.Context, userID, inviteCode string) (int64, error) {
	var storeID int64
	err := r.db.QueryRow(ctx,
		`UPDATE public.profiles AS p
		 SET role = $3, store_id = s.id
		 FROM public.stores AS s
		 WHERE s.staff_invite_code = $1 AND p.id = $2
		 RETURNING p.store_id`,
		inviteCode, userID, models.RoleStaff,
	).Scan(&storeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	return storeID, nil
}
