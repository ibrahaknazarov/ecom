package controller

import (
	"bytes"
	mock_contracts "github.com/ibrahaknazarov/ecom/internal/contracts/mocks"
	"github.com/ibrahaknazarov/ecom/internal/errs"
	"github.com/ibrahaknazarov/ecom/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler_CreateProduct(t *testing.T) {
	type mockBehaviour func(s *mock_contracts.MockServiceI, p models.Product)

	testTable := []struct {
		name                 string
		inputBody            string
		inputProduct         models.Product
		mockBehaviour        mockBehaviour
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name: "OK",
			inputBody: `
					{
						"product_name": "iPhone Air",
						"manufacturer": "Apple",
						"product_count": 10,
						"price": 85000
					}`,
			inputProduct: models.Product{
				Manufacturer: "Apple",
				ProductName:  "iPhone Air",
				Price:        85000,
				ProductCount: 10,
			},
			mockBehaviour: func(s *mock_contracts.MockServiceI, p models.Product) {
				s.EXPECT().CreateProduct(p).Return(nil)
			},
			expectedStatusCode:   http.StatusCreated,
			expectedResponseBody: `{"message":"Product created successfully"}`,
		},
		{
			name:                 "Empty fields",
			inputBody:            `{}`,
			mockBehaviour:        func(s *mock_contracts.MockServiceI, p models.Product) {},
			expectedStatusCode:   http.StatusUnprocessableEntity,
			expectedResponseBody: `{"error":"invalid field value"}`,
		},
		{
			name: "Service failure",
			inputBody: `
					{
						"product_name": "Air",
						"manufacturer": "Apple",
						"product_count": 10,
						"price": 85000
					}`,
			inputProduct: models.Product{
				Manufacturer: "Apple",
				ProductName:  "Air",
				Price:        85000,
				ProductCount: 10,
			},
			mockBehaviour: func(s *mock_contracts.MockServiceI, p models.Product) {
				s.EXPECT().CreateProduct(p).Return(errs.ErrInvalidProductName)
			},
			expectedStatusCode:   http.StatusUnprocessableEntity,
			expectedResponseBody: `{"error":"invalid product name, min 4 symbols"}`,
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			// Init deps
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			svc := mock_contracts.NewMockServiceI(ctrl)
			testCase.mockBehaviour(svc, testCase.inputProduct)

			handler := NewController(svc)

			// Test server
			r := gin.New()
			r.POST("/products", handler.CreateProduct)

			// Test request
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(testCase.inputBody))

			// Perform request
			r.ServeHTTP(w, req)

			// Asser
			assert.Equal(t, testCase.expectedStatusCode, w.Code)
			assert.Equal(t, testCase.expectedResponseBody, w.Body.String())

		})
	}
}
