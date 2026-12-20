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
	"backend/middleware"
	"backend/services"

	"github.com/gin-gonic/gin"
)

// fakeProductService は service の代わり。決めた値を返し、受け取った引数を覚える。
// Scan は product を、ListByStore は list を、Create は created を返す
type fakeProductService struct {
	product *response.ProductScan
	list    []response.StaffProduct
	created *response.StaffProduct
	err     error

	called     bool
	gotStoreID int64
	gotBarcode string
	gotCreate  request.CreateProductRequest
}

func (f *fakeProductService) Scan(_ context.Context, storeID int64, barcode string) (*response.ProductScan, error) {
	f.called = true
	f.gotStoreID = storeID
	f.gotBarcode = barcode
	return f.product, f.err
}

func (f *fakeProductService) ListByStore(_ context.Context, storeID int64) ([]response.StaffProduct, error) {
	f.called = true
	f.gotStoreID = storeID
	return f.list, f.err
}

func (f *fakeProductService) Create(_ context.Context, storeID int64, req request.CreateProductRequest) (*response.StaffProduct, error) {
	f.called = true
	f.gotStoreID = storeID
	f.gotCreate = req
	return f.created, f.err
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
			wantBody: `{"id":1,"name":"お茶 500ml","volume_ml":null,"price":150,"in_stock":true}`,
		},
		{
			name:     "在庫0でも200で in_stock が false",
			query:    "?store_id=1&barcode=4900000000054",
			svc:      &fakeProductService{product: &response.ProductScan{ID: 5, Name: "グミ", Price: 120, InStock: false}},
			wantCode: http.StatusOK,
			wantBody: `{"id":5,"name":"グミ","volume_ml":null,"price":120,"in_stock":false}`,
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

const testUserID = "00000000-0000-0000-0000-00000000d001"

// serveStaffList は、DevAuth で店舗 storeID のスタッフが呼んだことにして GET /staff/products を叩く
func serveStaffList(svc services.ProductService, storeID int64) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/staff/products", middleware.DevAuth(testUserID, storeID), NewProductController(svc).ListForStaff)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/staff/products", nil))
	return w
}

func TestListForStaff(t *testing.T) {
	tests := []struct {
		name     string
		svc      *fakeProductService
		wantCode int
		wantBody string
	}{
		{
			name: "自店舗の商品を、名前・価格・在庫数つきで返す",
			svc: &fakeProductService{list: []response.StaffProduct{
				{ID: 1, Barcode: "4900000000016", Name: "お茶 500ml", Price: 150, Quantity: 12},
				{ID: 5, Barcode: "4900000000054", Name: "グミ", Price: 120, Quantity: 0},
			}},
			wantCode: http.StatusOK,
			wantBody: `[{"id":1,"barcode":"4900000000016","name":"お茶 500ml","volume_ml":null,"price":150,"quantity":12},` +
				`{"id":5,"barcode":"4900000000054","name":"グミ","volume_ml":null,"price":120,"quantity":0}]`,
		},
		{
			name:     "商品が無ければ200で空の配列",
			svc:      &fakeProductService{list: []response.StaffProduct{}},
			wantCode: http.StatusOK,
			wantBody: `[]`,
		},
		{
			name:     "エラーは500で、中身を見せない",
			svc:      &fakeProductService{err: errors.New("connection refused")},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"error":"internal server error"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serveStaffList(tt.svc, 1)
			if w.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", w.Code, tt.wantCode)
			}
			if w.Body.String() != tt.wantBody {
				t.Errorf("body = %s, want %s", w.Body.String(), tt.wantBody)
			}
		})
	}
}

// 店舗はミドルウェアが入れた store_id を使い、クエリで別の店舗を指定しても無視すること
func TestListForStaff_UsesStoreFromMiddleware(t *testing.T) {
	svc := &fakeProductService{list: []response.StaffProduct{}}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/staff/products", middleware.DevAuth(testUserID, 2), NewProductController(svc).ListForStaff)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/staff/products?store_id=3", nil))

	if svc.gotStoreID != 2 {
		t.Errorf("service got store_id=%d, want 2（ミドルウェアの店舗）", svc.gotStoreID)
	}
}

// serveStaffCreate は、DevAuth で店舗 storeID のスタッフが呼んだことにして POST /staff/products に body を送る
func serveStaffCreate(svc services.ProductService, storeID int64, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/staff/products", middleware.DevAuth(testUserID, storeID), NewProductController(svc).CreateForStaff)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/staff/products", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func TestCreateForStaff(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		svc      *fakeProductService
		wantCode int
		wantBody string
	}{
		{
			name:     "登録できたら201で、作った商品を返す",
			body:     `{"barcode":"4900000000115","name":"いろはす","volume_ml":500,"price":130,"quantity":12}`,
			svc:      &fakeProductService{created: &response.StaffProduct{ID: 11, Barcode: "4900000000115", Name: "いろはす", VolumeML: intPtr(500), Price: 130, Quantity: 12}},
			wantCode: http.StatusCreated,
			wantBody: `{"id":11,"barcode":"4900000000115","name":"いろはす","volume_ml":500,"price":130,"quantity":12}`,
		},
		{
			name:     "容量なし（null）でも登録できる",
			body:     `{"barcode":"4900000000023","name":"おにぎり 鮭","volume_ml":null,"price":160,"quantity":10}`,
			svc:      &fakeProductService{created: &response.StaffProduct{ID: 13, Barcode: "4900000000023", Name: "おにぎり 鮭", Price: 160, Quantity: 10}},
			wantCode: http.StatusCreated,
			wantBody: `{"id":13,"barcode":"4900000000023","name":"おにぎり 鮭","volume_ml":null,"price":160,"quantity":10}`,
		},
		{
			name:     "名前が空白だけなら400",
			body:     `{"barcode":"4900000000115","name":"  ","price":100,"quantity":12}`,
			svc:      &fakeProductService{err: services.ErrInvalidProductName},
			wantCode: http.StatusBadRequest,
			wantBody: `{"error":"name must not be blank"}`,
		},
		{
			name:     "0円・在庫0も登録できる",
			body:     `{"barcode":"4900000000122","name":"試供品","price":0,"quantity":0}`,
			svc:      &fakeProductService{created: &response.StaffProduct{ID: 12, Barcode: "4900000000122", Name: "試供品", Price: 0, Quantity: 0}},
			wantCode: http.StatusCreated,
			wantBody: `{"id":12,"barcode":"4900000000122","name":"試供品","volume_ml":null,"price":0,"quantity":0}`,
		},
		{
			name:     "同じバーコードがあれば409",
			body:     `{"barcode":"4900000000016","name":"お茶 500ml","price":150,"quantity":12}`,
			svc:      &fakeProductService{err: services.ErrProductAlreadyExists},
			wantCode: http.StatusConflict,
			wantBody: `{"error":"product already exists"}`,
		},
		{
			name:     "ほかのエラーは500で、中身を見せない",
			body:     `{"barcode":"4900000000115","name":"水 500ml","price":100,"quantity":12}`,
			svc:      &fakeProductService{err: errors.New("connection refused")},
			wantCode: http.StatusInternalServerError,
			wantBody: `{"error":"internal server error"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serveStaffCreate(tt.svc, 1, tt.body)
			if w.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", w.Code, tt.wantCode)
			}
			if w.Body.String() != tt.wantBody {
				t.Errorf("body = %s, want %s", w.Body.String(), tt.wantBody)
			}
		})
	}
}

// 店舗はミドルウェアが入れた store_id を使い、body に store_id を入れても無視すること。
// body の値はそのまま service に渡ること
func TestCreateForStaff_PassesToService(t *testing.T) {
	svc := &fakeProductService{created: &response.StaffProduct{}}
	serveStaffCreate(svc, 2, `{"store_id":3,"barcode":"4900000000115","name":"水 500ml","price":100,"quantity":12}`)

	if svc.gotStoreID != 2 {
		t.Errorf("service got store_id=%d, want 2（ミドルウェアの店舗）", svc.gotStoreID)
	}
	got := svc.gotCreate
	if got.Barcode != "4900000000115" || got.Name != "水 500ml" ||
		got.Price == nil || *got.Price != 100 || got.Quantity == nil || *got.Quantity != 12 {
		t.Errorf("service got %+v, want barcode=4900000000115 name=水 500ml price=100 quantity=12", got)
	}
}

// 入力がおかしいときは400で、service を呼ばないこと
func TestCreateForStaff_BadRequest(t *testing.T) {
	for _, tt := range []struct {
		name string
		body string
	}{
		{"barcode がない", `{"name":"水 500ml","price":100,"quantity":12}`},
		{"barcode が空", `{"barcode":"","name":"水 500ml","price":100,"quantity":12}`},
		{"name がない", `{"barcode":"4900000000115","price":100,"quantity":12}`},
		{"price がない", `{"barcode":"4900000000115","name":"水 500ml","quantity":12}`},
		{"quantity がない", `{"barcode":"4900000000115","name":"水 500ml","price":100}`},
		{"price がマイナス", `{"barcode":"4900000000115","name":"水 500ml","price":-1,"quantity":12}`},
		{"quantity がマイナス", `{"barcode":"4900000000115","name":"水 500ml","price":100,"quantity":-1}`},
		{"price が数字でない", `{"barcode":"4900000000115","name":"水 500ml","price":"100","quantity":12}`},
		{"JSON でない", `barcode=4900000000115`},
		{"barcode に数字以外", `{"barcode":"490000000011A","name":"水","price":100,"quantity":12}`},
		{"barcode が12桁", `{"barcode":"490000000011","name":"水","price":100,"quantity":12}`},
		{"barcode にマイナス", `{"barcode":"-1234567","name":"水","price":100,"quantity":12}`},
		{"volume_ml が0", `{"barcode":"4900000000115","name":"水","volume_ml":0,"price":100,"quantity":12}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeProductService{}
			w := serveStaffCreate(svc, 1, tt.body)
			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", w.Code, http.StatusBadRequest)
			}
			if want := `{"error":"barcode must be 8 or 13 digits, name is required, price and quantity must be 0 or more, volume_ml must be 1 or more"}`; w.Body.String() != want {
				t.Errorf("body = %s, want %s", w.Body.String(), want)
			}
			if svc.called {
				t.Error("400 なのに service が呼ばれている")
			}
		})
	}
}

func intPtr(n int) *int { return &n }
