package controllers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/dto/request"
	"backend/dto/response"
	"backend/services"

	"github.com/gin-gonic/gin"
)

// fakeProductService は service の代わり。Scan で決めた値を返し、受け取った引数を覚える
type fakeProductService struct {
	product *response.ProductScan
	err     error

	called     bool
	gotStoreID int64
	gotBarcode string
}

func (f *fakeProductService) Scan(_ context.Context, storeID int64, barcode string) (*response.ProductScan, error) {
	f.called = true
	f.gotStoreID = storeID
	f.gotBarcode = barcode
	return f.product, f.err
}

func (f *fakeProductService) ListByStore(context.Context, int64) ([]response.StaffProduct, error) {
	return nil, nil
}

func (f *fakeProductService) Create(context.Context, int64, request.CreateProductRequest) (*response.StaffProduct, error) {
	return nil, nil
}

func serveScan(svc services.ProductService, query string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/products/scan", NewProductController(svc).Scan)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/products/scan"+query, nil))
	return w
}

func TestScan(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		svc      *fakeProductService
		wantCode int
		wantBody string
	}{
		{
			name:     "在庫あり",
			query:    "?store_id=1&barcode=4900000000016",
			svc:      &fakeProductService{product: &response.ProductScan{ID: 1, Name: "お茶 500ml", Price: 150, InStock: true}},
			wantCode: http.StatusOK,
			wantBody: `{"id":1,"name":"お茶 500ml","price":150,"in_stock":true}`,
		},
		{
			name:     "在庫0でも200で in_stock が false",
			query:    "?store_id=1&barcode=4900000000054",
			svc:      &fakeProductService{product: &response.ProductScan{ID: 5, Name: "グミ", Price: 120, InStock: false}},
			wantCode: http.StatusOK,
			wantBody: `{"id":5,"name":"グミ","price":120,"in_stock":false}`,
		},
		{
			name:     "商品が無ければ404",
			query:    "?store_id=1&barcode=0000000000000",
			svc:      &fakeProductService{err: services.ErrProductNotFound},
			wantCode: http.StatusNotFound,
			wantBody: `{"error":"product not found"}`,
		},
		{
			name:     "ほかのエラーは500で、中身を見せない",
			query:    "?store_id=1&barcode=4900000000016",
			svc:      &fakeProductService{err: errors.New("connection refused")},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"error":"internal server error"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serveScan(tt.svc, tt.query)
			if w.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", w.Code, tt.wantCode)
			}
			if w.Body.String() != tt.wantBody {
				t.Errorf("body = %s, want %s", w.Body.String(), tt.wantBody)
			}
		})
	}
}

// クエリの値がそのまま service に渡ること
func TestScan_PassesQueryToService(t *testing.T) {
	svc := &fakeProductService{product: &response.ProductScan{}}
	serveScan(svc, "?store_id=2&barcode=4900000000023")
	if svc.gotStoreID != 2 || svc.gotBarcode != "4900000000023" {
		t.Errorf("service got store_id=%d barcode=%q, want 2 and 4900000000023", svc.gotStoreID, svc.gotBarcode)
	}
}

// クエリがおかしいときは400で、service を呼ばないこと
func TestScan_BadQuery(t *testing.T) {
	for _, query := range []string{
		"",                            // 両方ない
		"?barcode=4900000000016",      // store_id がない
		"?store_id=1",                 // barcode がない
		"?store_id=1&barcode=",        // barcode が空
		"?store_id=abc&barcode=49000", // store_id が数字でない
	} {
		t.Run(query, func(t *testing.T) {
			svc := &fakeProductService{}
			w := serveScan(svc, query)
			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
			}
			if want := `{"error":"store_id and barcode are required"}`; w.Body.String() != want {
				t.Errorf("body = %s, want %s", w.Body.String(), want)
			}
			if svc.called {
				t.Error("400 なのに service が呼ばれている")
			}
		})
	}
}
