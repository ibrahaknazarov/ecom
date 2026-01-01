package models

type Product struct {
	ID           int     `json:"id" db:"id"`
	ProductName  string  `json:"product_name" db:"product_name"`
	Manufacturer string  `json:"manufacturer" db:"manufacturer"`
	ProductCount int     `json:"product_count" db:"product_count"`
	Price        float64 `json:"price" db:"price"`
}
