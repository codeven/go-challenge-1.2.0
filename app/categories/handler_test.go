package categories

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/category"
	"github.com/stretchr/testify/assert"
)

// mockCategoryService is a mock implementation of category.Service for testing
type mockCategoryService struct {
	findFunc   func() ([]category.Category, error)
	createFunc func(c *category.Category) error
}

func (m *mockCategoryService) Find() ([]category.Category, error) {
	if m.findFunc != nil {
		return m.findFunc()
	}
	return []category.Category{}, nil
}

func (m *mockCategoryService) Create(c *category.Category) error {
	if m.createFunc != nil {
		return m.createFunc(c)
	}
	return nil
}

func TestNewCategoriesHandler(t *testing.T) {
	t.Run("creates handler with service", func(t *testing.T) {
		mockService := &mockCategoryService{}
		handler := NewCategoriesHandler(mockService)

		assert.NotNil(t, handler)
		assert.Equal(t, mockService, handler.service)
	})
}

func TestHandleGet(t *testing.T) {
	t.Run("successful response with categories", func(t *testing.T) {
		mockService := &mockCategoryService{
			findFunc: func() ([]category.Category, error) {
				return []category.Category{
					{
						ID:   1,
						Code: "CAT001",
						Name: "Clothing",
					},
					{
						ID:   2,
						Code: "CAT002",
						Name: "Shoes",
					},
					{
						ID:   3,
						Code: "CAT003",
						Name: "Accessories",
					},
				}, nil
			},
		}

		handler := NewCategoriesHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))

		var response []CategoryItemResponse
		err := json.NewDecoder(recorder.Body).Decode(&response)
		assert.NoError(t, err)

		assert.Len(t, response, 3)
		assert.Equal(t, "CAT001", response[0].Code)
		assert.Equal(t, "Clothing", response[0].Name)
		assert.Equal(t, "CAT002", response[1].Code)
		assert.Equal(t, "Shoes", response[1].Name)
		assert.Equal(t, "CAT003", response[2].Code)
		assert.Equal(t, "Accessories", response[2].Name)
	})

	t.Run("successful response with empty categories", func(t *testing.T) {
		mockService := &mockCategoryService{
			findFunc: func() ([]category.Category, error) {
				return []category.Category{}, nil
			},
		}

		handler := NewCategoriesHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))

		var response []CategoryItemResponse
		err := json.NewDecoder(recorder.Body).Decode(&response)
		assert.NoError(t, err)

		assert.Len(t, response, 0)
	})

	t.Run("service error returns internal server error", func(t *testing.T) {
		mockService := &mockCategoryService{
			findFunc: func() ([]category.Category, error) {
				return nil, errors.New("database connection error")
			},
		}

		handler := NewCategoriesHandler(mockService)
		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		recorder := httptest.NewRecorder()

		handler.HandleGet(recorder, req)

		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "database connection error")
	})
}

func TestHandleCreate(t *testing.T) {
	t.Run("successful category creation", func(t *testing.T) {
		var capturedCategory *category.Category
		mockService := &mockCategoryService{
			createFunc: func(c *category.Category) error {
				capturedCategory = c
				return nil
			},
		}

		handler := NewCategoriesHandler(mockService)

		requestBody := CategoryCreateRequest{
			Name: "Clothing",
			Code: "CAT001",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()

		handler.HandleCreate(recorder, req)

		assert.Equal(t, http.StatusCreated, recorder.Code)
		assert.NotNil(t, capturedCategory)
		assert.Equal(t, "Clothing", capturedCategory.Name)
		assert.Equal(t, "CAT001", capturedCategory.Code)
		assert.Equal(t, uint(0), capturedCategory.ID) // ID not set before creation
	})

	t.Run("invalid JSON returns bad request", func(t *testing.T) {
		mockService := &mockCategoryService{}
		handler := NewCategoriesHandler(mockService)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()

		handler.HandleCreate(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("empty JSON body returns bad request", func(t *testing.T) {
		mockService := &mockCategoryService{}
		handler := NewCategoriesHandler(mockService)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader([]byte("")))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()

		handler.HandleCreate(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
	})

	t.Run("service error returns internal server error", func(t *testing.T) {
		mockService := &mockCategoryService{
			createFunc: func(c *category.Category) error {
				return errors.New("failed to save category")
			},
		}

		handler := NewCategoriesHandler(mockService)

		requestBody := CategoryCreateRequest{
			Name: "Shoes",
			Code: "CAT002",
		}
		bodyBytes, _ := json.Marshal(requestBody)

		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()

		handler.HandleCreate(recorder, req)

		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
		assert.Contains(t, recorder.Body.String(), "failed to save category")
	})
}
