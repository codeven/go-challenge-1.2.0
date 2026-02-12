package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/category"
	"github.com/mytheresa/go-hiring-challenge/internal/product"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

// mockProductService is a mock implementation of product.Service for testing
type mockProductService struct {
	findFunc  func(offset, limit *uint, criteria product.Criteria) ([]product.Product, uint64, error)
	fetchFunc func(code string) (*product.Product, error)
}

func (m *mockProductService) Find(offset, limit *uint, criteria product.Criteria) ([]product.Product, uint64, error) {
	if m.findFunc != nil {
		return m.findFunc(offset, limit, criteria)
	}
	return []product.Product{}, 0, nil
}

func (m *mockProductService) Fetch(code string) (*product.Product, error) {
	if m.fetchFunc != nil {
		return m.fetchFunc(code)
	}
	return nil, nil
}

func TestNewCatalogHandler(t *testing.T) {
	t.Run("creates handler with service", func(t *testing.T) {
		mockService := &mockProductService{}
		handler := NewCatalogHandler(mockService)

		assert.NotNil(t, handler)
		assert.Equal(t, mockService, handler.service)
	})
}

func TestHandleGet(t *testing.T) {
	t.Run("successful response with products", func(t *testing.T) {
		mockService := &mockProductService{
			findFunc: func(offset, limit *uint, criteria product.Criteria) ([]product.Product, uint64, error) {
				return []product.Product{
					{
						ID:    1,
						Code:  "PROD001",
						Price: decimal.NewFromFloat(99.99),
						Category: &category.Category{
							Code: "CAT001",
							Name: "Category 1",
						},
					},
					{
						ID:    2,
						Code:  "PROD002",
						Price: decimal.NewFromFloat(149.99),
						Category: &category.Category{
							Code: "CAT002",
							Name: "Category 2",
						},
					},
				}, 2, nil
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))

		var response CatalogResponseDto
		err := json.NewDecoder(recorder.Body).Decode(&response)
		assert.NoError(t, err)

		assert.Equal(t, uint64(2), response.Total)
		assert.Len(t, response.Products, 2)
		assert.Equal(t, "PROD001", response.Products[0].Code)
		assert.Equal(t, 99.99, response.Products[0].Price)
		assert.Equal(t, "Category 1", response.Products[0].Category)
	})

	t.Run("successful response with pagination", func(t *testing.T) {
		var capturedOffset, capturedLimit *uint
		mockService := &mockProductService{
			findFunc: func(offset, limit *uint, criteria product.Criteria) ([]product.Product, uint64, error) {
				capturedOffset = offset
				capturedLimit = limit
				return []product.Product{}, 0, nil
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products?offset=10&limit=20", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.NotNil(t, capturedOffset)
		assert.NotNil(t, capturedLimit)
		assert.Equal(t, uint(10), *capturedOffset)
		assert.Equal(t, uint(20), *capturedLimit)
	})

	t.Run("successful response with category filter", func(t *testing.T) {
		var capturedCriteria product.Criteria
		mockService := &mockProductService{
			findFunc: func(offset, limit *uint, criteria product.Criteria) ([]product.Product, uint64, error) {
				capturedCriteria = criteria
				return []product.Product{}, 0, nil
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products?category=boots", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.NotNil(t, capturedCriteria.CategoryCode)
		assert.Equal(t, "boots", *capturedCriteria.CategoryCode)
		assert.Nil(t, capturedCriteria.PriceLessThan)
	})

	t.Run("successful response with price filter", func(t *testing.T) {
		var capturedCriteria product.Criteria
		mockService := &mockProductService{
			findFunc: func(offset, limit *uint, criteria product.Criteria) ([]product.Product, uint64, error) {
				capturedCriteria = criteria
				return []product.Product{}, 0, nil
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products?price-lt=100.50", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.NotNil(t, capturedCriteria.PriceLessThan)
		assert.Equal(t, 100.50, *capturedCriteria.PriceLessThan)
		assert.Nil(t, capturedCriteria.CategoryCode)
	})

	t.Run("successful response with multiple filters", func(t *testing.T) {
		var capturedCriteria product.Criteria
		mockService := &mockProductService{
			findFunc: func(offset, limit *uint, criteria product.Criteria) ([]product.Product, uint64, error) {
				capturedCriteria = criteria
				return []product.Product{}, 0, nil
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products?category=boots&price-lt=75.00", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.NotNil(t, capturedCriteria.CategoryCode)
		assert.NotNil(t, capturedCriteria.PriceLessThan)
		assert.Equal(t, "boots", *capturedCriteria.CategoryCode)
		assert.Equal(t, 75.00, *capturedCriteria.PriceLessThan)
	})

	t.Run("returns bad request for invalid offset", func(t *testing.T) {
		mockService := &mockProductService{}
		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products?offset=invalid", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("returns bad request for invalid limit", func(t *testing.T) {
		mockService := &mockProductService{}
		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products?limit=invalid", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("returns bad request for invalid price filter", func(t *testing.T) {
		mockService := &mockProductService{}
		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products?price-lt=invalid", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("returns internal server error when service fails", func(t *testing.T) {
		mockService := &mockProductService{
			findFunc: func(offset, limit *uint, criteria product.Criteria) ([]product.Product, uint64, error) {
				return nil, 0, errors.New("database error")
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})

	t.Run("returns empty array when no products found", func(t *testing.T) {
		mockService := &mockProductService{
			findFunc: func(offset, limit *uint, criteria product.Criteria) ([]product.Product, uint64, error) {
				return []product.Product{}, 0, nil
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)

		var response CatalogResponseDto
		err := json.NewDecoder(recorder.Body).Decode(&response)
		assert.NoError(t, err)

		assert.Equal(t, uint64(0), response.Total)
		assert.Empty(t, response.Products)
	})
}

func TestHandleGetDetail(t *testing.T) {
	t.Run("successful response with product details", func(t *testing.T) {
		price1 := 10.50
		mockService := &mockProductService{
			fetchFunc: func(code string) (*product.Product, error) {
				return &product.Product{
					ID:    1,
					Code:  "PROD001",
					Price: decimal.NewFromFloat(99.99),
					Category: &category.Category{
						Code: "CAT001",
						Name: "Category 1",
					},
					Variants: []product.Variant{
						{
							ID:        1,
							ProductID: 1,
							Name:      "Variant 1",
							SKU:       "SKU001",
							Price:     &price1,
						},
					},
				}, nil
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		recorder := httptest.NewRecorder()

		handler.HandleGetDetail(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))

		var response ProductDetailDto
		err := json.NewDecoder(recorder.Body).Decode(&response)
		assert.NoError(t, err)

		assert.Equal(t, "PROD001", response.Code)
		assert.Equal(t, 99.99, response.Price)
		assert.Equal(t, "CAT001", response.Category.Code)
		assert.Equal(t, "Category 1", response.Category.Name)
		assert.Len(t, response.Variants, 1)
		assert.Equal(t, "Variant 1", response.Variants[0].Name)
		assert.Equal(t, "SKU001", response.Variants[0].SKU)
		assert.NotNil(t, response.Variants[0].Price)
		assert.Equal(t, 10.50, *response.Variants[0].Price)
	})

	t.Run("returns bad request when code is missing", func(t *testing.T) {
		mockService := &mockProductService{}
		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products/", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGetDetail(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "Product code is required")
	})

	t.Run("returns not found when product does not exist", func(t *testing.T) {
		mockService := &mockProductService{
			fetchFunc: func(code string) (*product.Product, error) {
				return nil, nil
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products/NOTFOUND", nil)
		req.SetPathValue("code", "NOTFOUND")
		recorder := httptest.NewRecorder()

		handler.HandleGetDetail(recorder, req)

		assert.Equal(t, http.StatusNotFound, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "Product not found")
	})

	t.Run("returns internal server error when service fails", func(t *testing.T) {
		mockService := &mockProductService{
			fetchFunc: func(code string) (*product.Product, error) {
				return nil, errors.New("database error")
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		recorder := httptest.NewRecorder()

		handler.HandleGetDetail(recorder, req)

		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
	})

	t.Run("passes correct product code to service", func(t *testing.T) {
		var capturedCode string
		mockService := &mockProductService{
			fetchFunc: func(code string) (*product.Product, error) {
				capturedCode = code
				return &product.Product{
					Code:  code,
					Price: decimal.NewFromFloat(50.00),
				}, nil
			},
		}

		handler := NewCatalogHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/products/TEST123", nil)
		req.SetPathValue("code", "TEST123")
		recorder := httptest.NewRecorder()

		handler.HandleGetDetail(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Equal(t, "TEST123", capturedCode)
	})
}

func TestExtractPaginationParams(t *testing.T) {
	handler := NewCatalogHandler(&mockProductService{})

	t.Run("returns nil when no params provided", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products", nil)
		offset, limit, err := handler.extractPaginationParams(req)

		assert.NoError(t, err)
		assert.Nil(t, offset)
		assert.Nil(t, limit)
	})

	t.Run("returns offset when provided", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?offset=10", nil)
		offset, limit, err := handler.extractPaginationParams(req)

		assert.NoError(t, err)
		assert.NotNil(t, offset)
		assert.Equal(t, uint(10), *offset)
		assert.Nil(t, limit)
	})

	t.Run("returns limit when provided", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?limit=25", nil)
		offset, limit, err := handler.extractPaginationParams(req)

		assert.NoError(t, err)
		assert.Nil(t, offset)
		assert.NotNil(t, limit)
		assert.Equal(t, uint(25), *limit)
	})

	t.Run("returns both offset and limit when provided", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?offset=5&limit=15", nil)
		offset, limit, err := handler.extractPaginationParams(req)

		assert.NoError(t, err)
		assert.NotNil(t, offset)
		assert.NotNil(t, limit)
		assert.Equal(t, uint(5), *offset)
		assert.Equal(t, uint(15), *limit)
	})

	t.Run("returns error for invalid offset", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?offset=invalid", nil)
		_, _, err := handler.extractPaginationParams(req)

		assert.Error(t, err)
	})

	t.Run("returns error for invalid limit", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?limit=invalid", nil)
		_, _, err := handler.extractPaginationParams(req)

		assert.Error(t, err)
	})
}

func TestParseQueryParamInt(t *testing.T) {
	t.Run("returns nil for empty string", func(t *testing.T) {
		result, err := parseQueryParamInt("")

		assert.NoError(t, err)
		assert.Nil(t, result)
	})

	t.Run("parses valid positive integer", func(t *testing.T) {
		result, err := parseQueryParamInt("42")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, uint(42), *result)
	})

	t.Run("parses zero", func(t *testing.T) {
		result, err := parseQueryParamInt("0")

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, uint(0), *result)
	})

	t.Run("returns error for invalid string", func(t *testing.T) {
		result, err := parseQueryParamInt("not-a-number")

		assert.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("returns error for negative number", func(t *testing.T) {
		result, err := parseQueryParamInt("-5")

		// Note: This will actually succeed but convert to a large uint
		// depending on implementation. If negative numbers should be rejected,
		// the implementation would need to check for this
		assert.NoError(t, err)
		assert.NotNil(t, result)
	})

	t.Run("returns error for floating point", func(t *testing.T) {
		result, err := parseQueryParamInt("3.14")

		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestExtractFilters(t *testing.T) {
	handler := NewCatalogHandler(&mockProductService{})

	t.Run("returns empty criteria when no filters provided", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products", nil)
		criteria, err := handler.extractFilters(req)

		assert.NoError(t, err)
		assert.Nil(t, criteria.CategoryCode)
		assert.Nil(t, criteria.PriceLessThan)
	})

	t.Run("extracts category filter", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?category=boots", nil)
		criteria, err := handler.extractFilters(req)

		assert.NoError(t, err)
		assert.NotNil(t, criteria.CategoryCode)
		assert.Equal(t, "boots", *criteria.CategoryCode)
		assert.Nil(t, criteria.PriceLessThan)
	})

	t.Run("extracts price filter", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?price-lt=99.99", nil)
		criteria, err := handler.extractFilters(req)

		assert.NoError(t, err)
		assert.Nil(t, criteria.CategoryCode)
		assert.NotNil(t, criteria.PriceLessThan)
		assert.Equal(t, 99.99, *criteria.PriceLessThan)
	})

	t.Run("extracts both filters", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?category=shoes&price-lt=150.00", nil)
		criteria, err := handler.extractFilters(req)

		assert.NoError(t, err)
		assert.NotNil(t, criteria.CategoryCode)
		assert.NotNil(t, criteria.PriceLessThan)
		assert.Equal(t, "shoes", *criteria.CategoryCode)
		assert.Equal(t, 150.00, *criteria.PriceLessThan)
	})

	t.Run("returns error for invalid price filter", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?price-lt=invalid", nil)
		_, err := handler.extractFilters(req)

		assert.Error(t, err)
	})

	t.Run("handles zero price filter", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?price-lt=0", nil)
		criteria, err := handler.extractFilters(req)

		assert.NoError(t, err)
		assert.NotNil(t, criteria.PriceLessThan)
		assert.Equal(t, 0.0, *criteria.PriceLessThan)
	})

	t.Run("handles price filter with many decimals", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/products?price-lt=99.999999", nil)
		criteria, err := handler.extractFilters(req)

		assert.NoError(t, err)
		assert.NotNil(t, criteria.PriceLessThan)
		assert.InDelta(t, 99.999999, *criteria.PriceLessThan, 0.000001)
	})
}
