package repositories

import (
	"context"
	"errors"

	"backend/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository interface {
	GetByBarcode(barcode string) (*models.Product, error)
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
