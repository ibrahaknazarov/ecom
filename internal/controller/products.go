package controller

import (
	"errors"
	"github.com/ibrahaknazarov/ecom/internal/errs"
	"github.com/ibrahaknazarov/ecom/internal/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

// GetAllProducts
// @Summary Получение продуктов
// @Description Получение списка всех продуктов
// @Tags Products
// @Produce json
// @Success 200 {array} models.Product
// @Failure 500 {object} CommonError
// @Router /products [get]
func (ctrl *Controller) GetAllProducts(c *gin.Context) {
	products, err := ctrl.service.GetAllProducts()
	if err != nil {
		ctrl.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, products)
}

// GetProductByID
// @Summary Получить продукт по ID
// @Description Получение продукта по ID
// @Tags Products
// @Produce json
// @Param id path int true "id продукта"
// @Success 200 {object} models.Product
// @Failure 400 {object} CommonError
// @Failure 404 {object} CommonError
// @Failure 500 {object} CommonError
// @Router /products/{id} [get]
func (ctrl *Controller) GetProductByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		ctrl.handleError(c, errs.ErrInvalidProductID)
		return
	}

	product, err := ctrl.service.GetProductByID(id)
	if err != nil {
		ctrl.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, product)
}

type CreateProductRequest struct {
	ProductName  string  `json:"product_name"`
	Manufacturer string  `json:"manufacturer"`
	ProductCount int     `json:"product_count"`
	Price        float64 `json:"price"`
}

// CreateProduct
// @Summary Добавление нового продукта
// @Description Добавление нового продукта
// @Tags Products
// @Consume json
// @Produce json
// @Param request_body body CreateProductRequest true "информация о новом продукте"
// @Success 201 {object} CommonResponse
// @Failure 400 {object} CommonError
// @Failure 422 {object} CommonError
// @Failure 500 {object} CommonError
// @Router /products [post]
func (ctrl *Controller) CreateProduct(c *gin.Context) {
	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		ctrl.handleError(c, errors.Join(errs.ErrInvalidRequestBody, err))
		return
	}

	if product.ProductName == "" || product.Manufacturer == "" || product.ProductCount < 0 || product.Price < 0 {
		ctrl.handleError(c, errs.ErrInvalidFieldValue)
		return
	}

	if err := ctrl.service.CreateProduct(product); err != nil {
		ctrl.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, CommonResponse{Message: "Product created successfully"})
}

// UpdateProductByID
// @Summary Обновить продукт по ID
// @Description Обновление продукта по ID
// @Tags Products
// @Consume json
// @Produce json
// @Param id path int true "id продукта"
// @Param request_body body CreateProductRequest true "информация о продукте"
// @Success 200 {object} CommonResponse
// @Failure 400 {object} CommonError
// @Failure 404 {object} CommonError
// @Failure 422 {object} CommonError
// @Failure 500 {object} CommonError
// @Router /products/{id} [put]
func (ctrl *Controller) UpdateProductByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		ctrl.handleError(c, errs.ErrInvalidProductID)
		return
	}

	var product models.Product
	if err = c.ShouldBindJSON(&product); err != nil {
		ctrl.handleError(c, errors.Join(errs.ErrInvalidRequestBody, err))
		return
	}

	if product.ProductName == "" || product.Manufacturer == "" || product.ProductCount < 0 || product.Price < 0 {
		ctrl.handleError(c, errs.ErrInvalidFieldValue)
		return
	}

	product.ID = id

	if err = ctrl.service.UpdateProductByID(product); err != nil {
		ctrl.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, CommonResponse{Message: "Product updated successfully"})
}

// DeleteProductByID
// @Summary Удалить продукт по ID
// @Description Удаление продукта по ID
// @Tags Products
// @Produce json
// @Param id path int true "id продукта"
// @Success 200 {object} CommonResponse
// @Failure 400 {object} CommonError
// @Failure 404 {object} CommonError
// @Failure 500 {object} CommonError
// @Router /products/{id} [delete]
func (ctrl *Controller) DeleteProductByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		ctrl.handleError(c, errs.ErrInvalidProductID)
		return
	}

	if err = ctrl.service.DeleteProductByID(id); err != nil {
		ctrl.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, CommonResponse{Message: "Product deleted successfully"})
}
