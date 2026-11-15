package services

import (
	"backend/dto/response"
	"backend/repositories"
)

type ProductService interface {
	GetByBarcode(barcode string) (*response.ProductGetByBarcode, error)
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
