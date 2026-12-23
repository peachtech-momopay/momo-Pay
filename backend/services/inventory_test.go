package services

import (
	"context"
	"errors"
	"testing"

	"backend/dto/request"
	"backend/models"
	"backend/repositories"
)

func TestAddStock(t *testing.T) {
	req := request.AddStockRequest{Barcode: "4900000000016", AddQuantity: 6}
	dbErr := errors.New("connection refused")

	t.Run("足したあとの商品を返す", func(t *testing.T) {
		repo := &fakeProductRepo{product: &models.Product{ID: 1, Name: "お茶", VolumeML: intPtr(500), Quantity: 26}}
		got, err := NewInventoryService(repo).AddStock(context.Background(), 1, req)
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if got.ID != 1 || got.Name != "お茶" || *got.VolumeML != 500 || got.Quantity != 26 {
			t.Errorf("got = %+v", got)
		}
		if repo.gotStoreID != 1 || repo.gotAddQuantity != 6 {
			t.Errorf("repository に渡した値 = (店舗%d, +%d), want (店舗1, +6)", repo.gotStoreID, repo.gotAddQuantity)
		}
	})
	t.Run("商品が無ければ ErrProductNotFound", func(t *testing.T) {
		_, err := NewInventoryService(&fakeProductRepo{err: repositories.ErrNotFound}).AddStock(context.Background(), 1, req)
		if !errors.Is(err, ErrProductNotFound) {
			t.Errorf("err = %v, want ErrProductNotFound", err)
		}
	})
	t.Run("DB のエラーはそのまま返す", func(t *testing.T) {
		_, err := NewInventoryService(&fakeProductRepo{err: dbErr}).AddStock(context.Background(), 1, req)
		if !errors.Is(err, dbErr) {
			t.Errorf("err = %v, want %v", err, dbErr)
		}
	})
}
