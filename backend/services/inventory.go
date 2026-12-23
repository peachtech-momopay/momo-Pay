package services

import (
	"context"
	"errors"

	"backend/dto/request"
	"backend/dto/response"
	"backend/repositories"
)

type InventoryService interface {
	AddStock(ctx context.Context, storeID int64, req request.AddStockRequest) (*response.Stock, error)
}

type inventoryService struct {
	productRepo repositories.ProductRepository
}

func NewInventoryService(productRepo repositories.ProductRepository) InventoryService {
	return &inventoryService{productRepo: productRepo}
}

// AddStock は、店舗の商品の在庫を足して、足したあとの在庫数を返す。
// その店舗にバーコードの商品が無ければ（ほかの店の商品も）ErrProductNotFound
func (s *inventoryService) AddStock(ctx context.Context, storeID int64, req request.AddStockRequest) (*response.Stock, error) {
	product, err := s.productRepo.AddStock(ctx, storeID, req.Barcode, req.AddQuantity)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}
	return &response.Stock{
		ID:       product.ID,
		Name:     product.Name,
		VolumeML: product.VolumeML,
		Quantity: product.Quantity,
	}, nil
}
