package contracts

import (
	"github.com/ibrahaknazarov/ecom/internal/models"
)

type ServiceI interface {
	GetAllProducts() (products []models.Product, err error)
	GetProductByID(id int) (product models.Product, err error)
	CreateProduct(product models.Product) (err error)
	UpdateProductByID(product models.Product) (err error)
	DeleteProductByID(id int) (err error)
}
