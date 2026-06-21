package request

type CreateProduct struct {
	Barcode     string `json:"barcode" binding:"required"`
	Name        string `json:"name" binding:"required"`
	NormalPrice int    `json:"normal_price" binding:"required,min=0"`
}
