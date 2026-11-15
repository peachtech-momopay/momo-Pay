package repositories

import (
	"context"
	"errors"

	"backend/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound は、探した行が無かったことを表す。pgx.ErrNoRows を外の層に漏らさないために使う
var ErrNotFound = errors.New("not found")

type ProductRepository interface {
	GetByBarcode(barcode string) (*models.Product, error)
	FindByStoreAndBarcode(ctx context.Context, storeID int64, barcode string) (*models.Product, error)
}

type productRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) GetByBarcode(barcode string) (*models.Product, error) {
	var p models.Product
	err := r.db.QueryRow(context.Background(),
		`SELECT id, store_id, barcode, name, price, quantity, created_at, updated_at
		 FROM products WHERE barcode = $1`,
		barcode,
	).Scan(&p.ID, &p.StoreID, &p.Barcode, &p.Name, &p.Price, &p.Quantity, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("product not found")
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// FindByStoreAndBarcode は、店舗とバーコードが一致する商品を1件返す。
// スキャンに要る列（id・name・price・quantity）だけを読む。無ければ ErrNotFound
func (r *productRepository) FindByStoreAndBarcode(ctx context.Context, storeID int64, barcode string) (*models.Product, error) {
	p := models.Product{StoreID: storeID, Barcode: barcode}
	err := r.db.QueryRow(ctx,
		`SELECT id, name, price, quantity
		 FROM public.products
		 WHERE store_id = $1 AND barcode = $2`,
		storeID, barcode,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Quantity)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}
