package response

import "time"

type Product struct {
	ID          int64     `json:"id"`
	Barcode     string    `json:"barcode"`
	Name        string    `json:"name"`
	NormalPrice int       `json:"normal_price"`
	CreatedAt   time.Time `json:"created_at"`
}
