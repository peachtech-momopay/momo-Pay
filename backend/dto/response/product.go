package response

import "backend/models"

type ProductGetByBarcode struct {
	*models.Product
}

func NewProductGetByBarcode(product *models.Product) *ProductGetByBarcode {
	return &ProductGetByBarcode{product}
}
