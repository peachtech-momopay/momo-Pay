package response

// ProductScan は GET /products/scan で返す形（docs/api.md）。
// 在庫数そのものは返さず、在庫があるかだけを InStock で伝える
type ProductScan struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Price   int    `json:"price"`
	InStock bool   `json:"in_stock"`
}
