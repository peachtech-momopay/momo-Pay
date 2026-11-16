package services

import (
	"context"
	"errors"
	"testing"

	"backend/models"
	"backend/repositories"
)

// fakeProductRepo は DB の代わり。FindByStoreAndBarcode で決めた値を返す
type fakeProductRepo struct {
	product *models.Product
	err     error
}

func (f *fakeProductRepo) FindByStoreAndBarcode(context.Context, int64, string) (*models.Product, error) {
	return f.product, f.err
}

func (f *fakeProductRepo) ListByStore(context.Context, int64) ([]models.Product, error) {
	return nil, nil
}

func (f *fakeProductRepo) Create(context.Context, *models.Product) (*models.Product, error) {
	return nil, nil
}

func TestScan_InStock(t *testing.T) {
	tests := []struct {
		name     string
		quantity int
		want     bool
	}{
		{"在庫が1以上なら true", 1, true},
		{"在庫が0なら false（エラーにはしない）", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeProductRepo{product: &models.Product{ID: 1, Name: "お茶 500ml", Price: 150, Quantity: tt.quantity}}
			got, err := NewProductService(repo).Scan(context.Background(), 1, "4900000000016")
			if err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if got.ID != 1 || got.Name != "お茶 500ml" || got.Price != 150 {
				t.Errorf("got = %+v, want id=1 name=お茶 500ml price=150", got)
			}
			if got.InStock != tt.want {
				t.Errorf("InStock = %v, want %v", got.InStock, tt.want)
			}
		})
	}
}

// 商品が無いときは ErrProductNotFound に変わること
func TestScan_NotFound(t *testing.T) {
	repo := &fakeProductRepo{err: repositories.ErrNotFound}
	_, err := NewProductService(repo).Scan(context.Background(), 1, "0000000000000")
	if !errors.Is(err, ErrProductNotFound) {
		t.Errorf("err = %v, want ErrProductNotFound", err)
	}
}

// DB のほかのエラーは、そのまま返すこと（controller で 500 になる）
func TestScan_OtherError(t *testing.T) {
	dbErr := errors.New("connection refused")
	repo := &fakeProductRepo{err: dbErr}
	_, err := NewProductService(repo).Scan(context.Background(), 1, "4900000000016")
	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want %v", err, dbErr)
	}
	if errors.Is(err, ErrProductNotFound) {
		t.Error("ほかのエラーが ErrProductNotFound になっている")
	}
}
