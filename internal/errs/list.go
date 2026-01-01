package errs

import "errors"

var (
	ErrNotFound = errors.New("not found")
	ErrProductNotFound = errors.New("product not found")
	ErrInvalidProductID = errors.New("invalid product ID")
	ErrInvalidRequestBody = errors.New("invalid request body")
	ErrInvalidFieldValue = errors.New("invalid field value")
	ErrInvalidProductName = errors.New("invalid product name")
)