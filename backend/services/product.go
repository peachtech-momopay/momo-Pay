package services

import (
	"context"
	"errors"
	"strings"

	"backend/dto/request"
	"backend/dto/response"
	"backend/models"
	"backend/repositories"
)

// ErrProductNotFound は、店舗とバーコードに一致する商品が無いこと。controller はこれを 404 にする
var ErrProductNotFound = errors.New("product not found")

// ErrProductAlreadyExists は、同じ店舗に同じバーコードの商品がもうあること。controller はこれを 409 にする
var ErrProductAlreadyExists = errors.New("product already exists")

// ErrInvalidProductName は、商品名が空白だけのこと。controller はこれを 400 にする
var ErrInvalidProductName = errors.New("name must not be blank")

type ProductService interface {
	Scan(ctx context.Context, storeID int64, barcode string) (*response.ProductScan, error)
	ListByStore(ctx context.Context, storeID int64) ([]response.StaffProduct, error)
	Create(ctx context.Context, storeID int64, req request.CreateProductRequest) (*response.StaffProduct, error)
}

type productService struct {
	productRepo repositories.ProductRepository
}

func NewProductService(productRepo repositories.ProductRepository) ProductService {
	return &productService{productRepo: productRepo}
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
		ID:       product.ID,
		Name:     product.Name,
		VolumeML: product.VolumeML,
		Price:    product.Price,
		InStock:  product.Quantity >= 1,
	}, nil
}

// ListByStore は、スタッフの店舗の商品一覧を返す。
// 1件も無いときは nil ではなく空のスライスを返す（JSON で null ではなく [] にするため）
func (s *productService) ListByStore(ctx context.Context, storeID int64) ([]response.StaffProduct, error) {
	products, err := s.productRepo.ListByStore(ctx, storeID)
	if err != nil {
		return nil, err
	}
	list := make([]response.StaffProduct, 0, len(products))
	for _, p := range products {
		list = append(list, toStaffProduct(&p))
	}
	return list, nil
}

// Create は、スタッフの店舗に商品を登録して、登録した商品を返す。
// req は controller で binding を通したもの（Price・Quantity は nil でなく、0以上）を受け取る。
// 名前の前後の空白は取り、空白だけなら ErrInvalidProductName
func (s *productService) Create(ctx context.Context, storeID int64, req request.CreateProductRequest) (*response.StaffProduct, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrInvalidProductName
	}
	created, err := s.productRepo.Create(ctx, &models.Product{
		StoreID:  storeID,
		Barcode:  req.Barcode,
		Name:     name,
		VolumeML: req.VolumeML,
		Price:    *req.Price,
		Quantity: *req.Quantity,
	})
	if errors.Is(err, repositories.ErrDuplicate) {
		return nil, ErrProductAlreadyExists
	}
	if err != nil {
		return nil, err
	}
	res := toStaffProduct(created)
	return &res, nil
}

func toStaffProduct(p *models.Product) response.StaffProduct {
	return response.StaffProduct{
		ID:       p.ID,
		Barcode:  p.Barcode,
		Name:     p.Name,
		VolumeML: p.VolumeML,
		Price:    p.Price,
		Quantity: p.Quantity,
	}
}
