package repository

import (
	"context"
	"github.com/ibrahaknazarov/ecom/internal/models"
)

func (r *Repository) GetAllProducts(ctx context.Context) (products []models.Product, err error) {
	if err = r.db.SelectContext(ctx, &products, `
		SELECT id, product_name, manufacturer, product_count, price 
		FROM products
		ORDER BY id`); err != nil {
		return nil, r.translateError(err)
	}

	return products, nil
}

func (r *Repository) GetProductByID(ctx context.Context, id int) (product models.Product, err error) {
	if err = r.db.GetContext(ctx, &product, `
		SELECT id, product_name, manufacturer, product_count, price 
		FROM products
		WHERE id = $1`, id); err != nil {
		return models.Product{}, r.translateError(err)
	}

	return product, nil
}

func (r *Repository) CreateProduct(ctx context.Context, product models.Product) (err error) {
	_, err = r.db.ExecContext(ctx, `INSERT INTO products (product_name, manufacturer, price, product_count)
					VALUES ($1, $2, $3, $4)`,
		product.ProductName,
		product.Manufacturer,
		product.Price,
		product.ProductCount)
	if err != nil {
		return r.translateError(err)
	}

	return nil
}

func (r *Repository) UpdateProductByID(ctx context.Context, product models.Product) (err error) {
	_, err = r.db.ExecContext(ctx, `
		UPDATE products SET product_name = $1, 
		                    manufacturer = $2, 
		                    price = $3,
		                    product_count = $4
		                WHERE id = $5`,
		product.ProductName,
		product.Manufacturer,
		product.Price,
		product.ProductCount,
		product.ID)
	if err != nil {
		return r.translateError(err)
	}

	return nil
}

func (r *Repository) DeleteProductByID(ctx context.Context, id int) (err error) {
	_, err = r.db.ExecContext(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return r.translateError(err)
	}

	return nil
}
