package services

import (
	"context"
	"errors"

	"backend/dto/response"
	"backend/repositories"
)

// ErrProductNotFound は、店舗とバーコードに一致する商品が無いこと。controller はこれを 404 にする
var ErrProductNotFound = errors.New("product not found")

type ProductService interface {
	GetByBarcode(barcode string) (*response.ProductGetByBarcode, error)
	Scan(ctx context.Context, storeID int64, barcode string) (*response.ProductScan, error)
}

type productService struct {
	productRepo repositories.ProductRepository
}

func NewProductService(productRepo repositories.ProductRepository) ProductService {
	return &productService{productRepo: productRepo}
}

func (s *productService) GetByBarcode(barcode string) (*response.ProductGetByBarcode, error) {
	product, err := s.productRepo.GetByBarcode(barcode)
	if err != nil {
		return nil, err
	}
	return response.NewProductGetByBarcode(product), nil
}

// Scan は、スキャンした商品を返す。在庫が0でもエラーにはせず、InStock を false にする
func (s *productService) Scan(ctx context.Context, storeID int64, barcode string) (*response.ProductScan, error) {
	product, err := s.productRepo.FindByStoreAndBarcode(ctx, storeID, barcode)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}
	return &response.ProductScan{
		ID:      product.ID,
		Name:    product.Name,
		Price:   product.Price,
		InStock: product.Quantity >= 1,
	}, nil
}
