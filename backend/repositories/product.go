package repositories

import (
	"errors"
	"time"

	"backend/models"
)

type ProductRepository interface {
	GetByBarcode(barcode string) (*models.Product, error)
}

type productRepository struct{}

func NewProductRepository() ProductRepository {
	return &productRepository{}
}

func (r *productRepository) GetByBarcode(barcode string) (*models.Product, error) {
	// TODO: DB実装に差し替える
	if barcode == "" {
		return nil, errors.New("product not found")
	}
	return &models.Product{
		ID:          1,
		Barcode:     barcode,
		Name:        "午後の紅茶 ストレートティー",
		NormalPrice: 150,
		CreatedAt:   time.Now(),
	}, nil
}
