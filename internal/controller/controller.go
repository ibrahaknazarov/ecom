package controller

import (
	"errors"
	"github.com/ibrahaknazarov/ecom/internal/contracts"
	"github.com/ibrahaknazarov/ecom/internal/errs"
	"github.com/gin-gonic/gin"
	"net/http"
)

type Controller struct {
	router      *gin.Engine
	services    contracts.Services
}

func NewController(service contracts.ServiceI) *Controller {
	return &Controller{
		service: service,
		router:  gin.Default(),
	}
}

func (ctrl *Controller) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, errs.ErrProductNotfound) || errors.Is(err, errs.ErrNotfound):
		c.JSON(http.StatusNotFound, CommonError{Error: err.Error()})
	case errors.Is(err, errs.ErrInvalidProductID) || errors.Is(err, errs.ErrInvalidRequestBody):
		c.JSON(http.StatusBadRequest, CommonError{Error: err.Error()})
	case errors.Is(err, errs.ErrInvalidFieldValue) || errors.Is(err, errs.ErrInvalidProductName):
		c.JSON(http.StatusUnprocessableEntity, CommonError{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, CommonError{Error: err.Error()})
	}
}