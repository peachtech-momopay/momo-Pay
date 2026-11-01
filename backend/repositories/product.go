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
		`SELECT id, barcode, name, normal_price, created_at FROM products WHERE barcode = $1`,
		barcode,
	).Scan(&p.ID, &p.Barcode, &p.Name, &p.NormalPrice, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("product not found")
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}
