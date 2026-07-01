package usecases

import (
	"backend/dto/response"
	"backend/repositories"
)

type ProductUsecase interface {
	GetByBarcode(barcode string) (*response.ProductGetByBarcode, error)
}

type productUsecase struct {
	productRepo repositories.ProductRepository
}

func NewProductUsecase(productRepo repositories.ProductRepository) ProductUsecase {
	return &productUsecase{productRepo: productRepo}
}

func (u *productUsecase) GetByBarcode(barcode string) (*response.ProductGetByBarcode, error) {
	product, err := u.productRepo.GetByBarcode(barcode)
	if err != nil {
		return nil, err
	}
	return response.NewProductGetByBarcode(product), nil
}
