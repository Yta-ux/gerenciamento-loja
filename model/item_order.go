package model

type ItemOrder struct {
	ID string `json:"id"`
	OrderID string `json:"order_id"`
	ProductID string `json:"product_id"`
	ProductName string  `json:"product_name,omitempty"` 
	Quantity int `json:"quantity"`
	Price float64 `json:"price"`
	
}