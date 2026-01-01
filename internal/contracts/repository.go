package contracts

import (
	"context"
	"github.com/ibrahaknazarov/ecom/internal/models"
)


type RepositoryI interface {
	GetAllProducts(ctx context.Context) (products []models.Product, err error)
	GetProductByID(ctx context.Context, id int) (product models.Product, err error)
	CreateProduct(ctx context.Context, product models.Product) (err error)
	UpdateProductByID(ctx context.Context, product models.Product) (err error)
	DeleteProductByID(ctx context.Context, id int) (err error)
}
