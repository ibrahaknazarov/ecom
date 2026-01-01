package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/ibrahaknazarov/ecom/internal/errs"
	"github.com/ibrahaknazarov/ecom/internal/models"
	"time"
)

var (
	defaultTTL = time.Minute * 5
)

func (s *Service) GetAllProducts() (products []models.Product, err error) {
	ctx := context.Background()
	products, err = s.repository.GetAllProducts(ctx)
	if err != nil {
		return nil, err
	}

	return products, nil
}

func (s *Service) GetProductByID(id int) (product models.Product, err error) {
	ctx := context.Background()
	// 1. Обращаемся в кэш (redis) и проверяем есть ли продукт с таким id
	err = s.cache.Get(ctx, fmt.Sprintf("product_%d", id), &product)
	if err == nil {
		// 2. Если есть, то возвращаем клиенту
		return product, nil
	}

	//if !errors.Is(err, redis.Nil) {
	//	return models.Product{}, err
	//}

	// 3. Если нет, то обращаемся в бд (postgres)
	product, err = s.repository.GetProductByID(ctx, id)
	if err != nil {
		if errors.Is(err, errs.ErrNotfound) {
			return models.Product{}, errs.ErrProductNotfound
		}
		return models.Product{}, err
	}

	// 3.1 Сохраняем в кэш (redis)
	if err = s.cache.Set(ctx, fmt.Sprintf("product_%d", product.ID), product, defaultTTL); err != nil {
		fmt.Printf("error during cache set: %v\n", err.Error())
	}

	// 3.2 Возвращаем клиенту
	return product, nil

}

func (s *Service) CreateProduct(product models.Product) (err error) {
	ctx := context.Background()
	if len(product.ProductName) < 4 {
		return errs.ErrInvalidProductName
	}

	err = s.repository.CreateProduct(ctx, product)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) UpdateProductByID(product models.Product) (err error) {
	ctx := context.Background()
	_, err = s.repository.GetProductByID(ctx, product.ID)
	if err != nil {
		if errors.Is(err, errs.ErrNotfound) {
			return errs.ErrProductNotfound
		}
		return err
	}

	err = s.repository.UpdateProductByID(ctx, product)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) DeleteProductByID(id int) (err error) {
	ctx := context.Background()
	_, err = s.repository.GetProductByID(ctx, id)
	if err != nil {
		if errors.Is(err, errs.ErrNotfound) {
			return errs.ErrProductNotfound
		}
		return err
	}

	err = s.repository.DeleteProductByID(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
