package services

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"backend/dto/request"
	"backend/dto/response"
	"backend/models"
	"backend/repositories"
)

// fakeProductRepo は DB の代わり。決めた値を返し、受け取った引数を覚える。
// FindByStoreAndBarcode と Create は product を、ListByStore と ListByStoreAndIDs は products を返す
type fakeProductRepo struct {
	product  *models.Product
	products []models.Product
	err      error

	gotStoreID int64
	gotCreate  *models.Product

	gotAddQuantity int
}

func (f *fakeProductRepo) FindByStoreAndBarcode(context.Context, int64, string) (*models.Product, error) {
	return f.product, f.err
}

func (f *fakeProductRepo) ListByStore(_ context.Context, storeID int64) ([]models.Product, error) {
	f.gotStoreID = storeID
	return f.products, f.err
}

// ListByStoreAndIDs は本物の DB と同じく、products のうち ids に入っているものだけを返す
func (f *fakeProductRepo) ListByStoreAndIDs(_ context.Context, storeID int64, ids []int64) ([]models.Product, error) {
	f.gotStoreID = storeID
	if f.err != nil {
		return nil, f.err
	}
	want := make(map[int64]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	found := []models.Product{}
	for _, p := range f.products {
		if want[p.ID] {
			found = append(found, p)
		}
	}
	return found, nil
}

func (f *fakeProductRepo) Create(_ context.Context, p *models.Product) (*models.Product, error) {
	f.gotCreate = p
	return f.product, f.err
}

func (f *fakeProductRepo) AddStock(_ context.Context, storeID int64, _ string, addQuantity int) (*models.Product, error) {
	f.gotStoreID = storeID
	f.gotAddQuantity = addQuantity
	return f.product, f.err
}

func intPtr(n int) *int { return &n }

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

// 一覧は、repository の商品を StaffProduct に詰め替えて、同じ順で返すこと
func TestListByStore(t *testing.T) {
	repo := &fakeProductRepo{products: []models.Product{
		{ID: 1, StoreID: 2, Barcode: "4900000000016", Name: "お茶 500ml", Price: 150, Quantity: 12},
		{ID: 5, StoreID: 2, Barcode: "4900000000054", Name: "グミ", Price: 120, Quantity: 0},
	}}
	got, err := NewProductService(repo).ListByStore(context.Background(), 2)
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if repo.gotStoreID != 2 {
		t.Errorf("repository got store_id=%d, want 2", repo.gotStoreID)
	}
	want := []response.StaffProduct{
		{ID: 1, Barcode: "4900000000016", Name: "お茶 500ml", Price: 150, Quantity: 12},
		{ID: 5, Barcode: "4900000000054", Name: "グミ", Price: 120, Quantity: 0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got = %+v, want %+v", got, want)
	}
}

// 商品が1件も無いときは、nil ではなく空のスライスを返すこと（JSON で [] になる）
func TestListByStore_Empty(t *testing.T) {
	for _, tt := range []struct {
		name     string
		products []models.Product
	}{
		{"repository が nil を返したとき", nil},
		{"repository が空のスライスを返したとき", []models.Product{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewProductService(&fakeProductRepo{products: tt.products}).ListByStore(context.Background(), 1)
			if err != nil {
				t.Fatalf("err = %v, want nil", err)
			}
			if got == nil || len(got) != 0 {
				t.Errorf("got = %#v, want 空のスライス", got)
			}
		})
	}
}

// DB のエラーは、そのまま返すこと（controller で 500 になる）
func TestListByStore_Error(t *testing.T) {
	dbErr := errors.New("connection refused")
	_, err := NewProductService(&fakeProductRepo{err: dbErr}).ListByStore(context.Background(), 1)
	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want %v", err, dbErr)
	}
}

// 登録は、引数の店舗とリクエストの値（名前は前後の空白を取る）で repository を呼び、作った商品を返すこと
func TestCreate(t *testing.T) {
	repo := &fakeProductRepo{product: &models.Product{ID: 11, StoreID: 2, Barcode: "4900000000115", Name: "水", VolumeML: intPtr(500), Price: 0, Quantity: 0}}
	req := request.CreateProductRequest{Barcode: "4900000000115", Name: " 水　", VolumeML: intPtr(500), Price: intPtr(0), Quantity: intPtr(0)}

	got, err := NewProductService(repo).Create(context.Background(), 2, req)
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	wantCreate := &models.Product{StoreID: 2, Barcode: "4900000000115", Name: "水", VolumeML: intPtr(500), Price: 0, Quantity: 0}
	if !reflect.DeepEqual(repo.gotCreate, wantCreate) {
		t.Errorf("repository got %+v, want %+v", repo.gotCreate, wantCreate)
	}
	want := &response.StaffProduct{ID: 11, Barcode: "4900000000115", Name: "水", VolumeML: intPtr(500), Price: 0, Quantity: 0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got = %+v, want %+v", got, want)
	}
}

// 名前が空白だけ（全角スペースも）なら ErrInvalidProductName で、repository を呼ばないこと
func TestCreate_BlankName(t *testing.T) {
	repo := &fakeProductRepo{}
	req := request.CreateProductRequest{Barcode: "4900000000115", Name: " 　 ", Price: intPtr(100), Quantity: intPtr(1)}
	_, err := NewProductService(repo).Create(context.Background(), 1, req)
	if !errors.Is(err, ErrInvalidProductName) {
		t.Errorf("err = %v, want ErrInvalidProductName", err)
	}
	if repo.gotCreate != nil {
		t.Error("名前が空白だけなのに repository を呼んでいる")
	}
}

// 同じ店舗に同じバーコードがあるときは ErrProductAlreadyExists に変わること
func TestCreate_Duplicate(t *testing.T) {
	repo := &fakeProductRepo{err: repositories.ErrDuplicate}
	req := request.CreateProductRequest{Barcode: "4900000000016", Name: "お茶 500ml", Price: intPtr(150), Quantity: intPtr(12)}
	_, err := NewProductService(repo).Create(context.Background(), 1, req)
	if !errors.Is(err, ErrProductAlreadyExists) {
		t.Errorf("err = %v, want ErrProductAlreadyExists", err)
	}
}

// DB のほかのエラーは、そのまま返すこと（controller で 500 になる）
func TestCreate_OtherError(t *testing.T) {
	dbErr := errors.New("connection refused")
	repo := &fakeProductRepo{err: dbErr}
	req := request.CreateProductRequest{Barcode: "4900000000016", Name: "お茶 500ml", Price: intPtr(150), Quantity: intPtr(12)}
	_, err := NewProductService(repo).Create(context.Background(), 1, req)
	if !errors.Is(err, dbErr) {
		t.Errorf("err = %v, want %v", err, dbErr)
	}
	if errors.Is(err, ErrProductAlreadyExists) {
		t.Error("ほかのエラーが ErrProductAlreadyExists になっている")
	}
}
