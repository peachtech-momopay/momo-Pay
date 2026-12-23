package controllers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/dto/request"
	"backend/dto/response"
	"backend/services"

	"github.com/gin-gonic/gin"
)

// fakeInventoryService は service の代わり。決めた値を返し、受け取った引数を覚える
type fakeInventoryService struct {
	stock *response.Stock
	err   error

	called     bool
	gotStoreID int64
	gotReq     request.AddStockRequest
}

func (f *fakeInventoryService) AddStock(_ context.Context, storeID int64, req request.AddStockRequest) (*response.Stock, error) {
	f.called = true
	f.gotStoreID = storeID
	f.gotReq = req
	return f.stock, f.err
}

// serveAddStock は、loginAs で店舗2のスタッフが呼んだことにして POST /staff/stock に body を送る
func serveAddStock(svc services.InventoryService, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/staff/stock", loginAs(testUserID, 2), NewInventoryController(svc).AddStock)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/staff/stock", strings.NewReader(body)))
	return w
}

func TestAddStock(t *testing.T) {
	const body = `{"barcode":"4900000000016","add_quantity":6,"store_id":9}`
	tests := []struct {
		name     string
		svc      *fakeInventoryService
		wantCode int
		wantBody string
	}{
		{
			name:     "足したあとの在庫数を返す",
			svc:      &fakeInventoryService{stock: &response.Stock{ID: 1, Name: "お茶", VolumeML: intPtr(500), Quantity: 26}},
			wantCode: http.StatusOK,
			wantBody: `{"id":1,"name":"お茶","volume_ml":500,"quantity":26}`,
		},
		{
			name:     "自分の店舗に商品が無ければ 404",
			svc:      &fakeInventoryService{err: services.ErrProductNotFound},
			wantCode: http.StatusNotFound,
			wantBody: `{"error":"product not found"}`,
		},
		{
			name:     "DB のエラーは 500 で、中身は見せない",
			svc:      &fakeInventoryService{err: errors.New("connection refused")},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"error":"internal server error"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serveAddStock(tt.svc, body)
			if w.Code != tt.wantCode || w.Body.String() != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", w.Code, w.Body.String(), tt.wantCode, tt.wantBody)
			}
			// 店舗はミドルウェアのもの。body に store_id を書かれても使わない
			if tt.svc.gotStoreID != 2 {
				t.Errorf("storeID = %d, want 2（ミドルウェアの店舗）", tt.svc.gotStoreID)
			}
			if tt.svc.gotReq.Barcode != "4900000000016" || tt.svc.gotReq.AddQuantity != 6 {
				t.Errorf("req = %+v", tt.svc.gotReq)
			}
		})
	}
}

// 入力がおかしいときは 400 で、service を呼ばないこと
func TestAddStock_BadRequest(t *testing.T) {
	for name, body := range map[string]string{
		"JSON でない":             `not json`,
		"barcode が無い":          `{"add_quantity":1}`,
		"add_quantity が無い":     `{"barcode":"4900000000016"}`,
		"add_quantity が0":      `{"barcode":"4900000000016","add_quantity":0}`,
		"add_quantity がマイナス":   `{"barcode":"4900000000016","add_quantity":-1}`,
		"add_quantity が小数":     `{"barcode":"4900000000016","add_quantity":1.5}`,
		"add_quantity が上限を超える": `{"barcode":"4900000000016","add_quantity":10001}`,
	} {
		t.Run(name, func(t *testing.T) {
			svc := &fakeInventoryService{}
			if w := serveAddStock(svc, body); w.Code != http.StatusBadRequest {
				t.Errorf("code = %d, want 400", w.Code)
			}
			if svc.called {
				t.Error("400 なのに service が呼ばれている")
			}
		})
	}
}
