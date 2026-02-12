package catalog

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/internal/product"
)

type CatalogHandler struct {
	service product.Service
}

func NewCatalogHandler(srv product.Service) *CatalogHandler {
	return &CatalogHandler{
		service: srv,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {

	var offset, limit *uint
	offset, limit, err := h.extractPaginationParams(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	criteria, err := h.extractFilters(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	items, total, err := h.service.Find(offset, limit, criteria)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Map response
	products := make([]ProductItemDto, len(items))
	for i, p := range items {
		products[i] = MapToProductItemDto(&p)
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := CatalogResponseDto{
		Total:    total,
		Products: products,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *CatalogHandler) HandleGetDetail(w http.ResponseWriter, r *http.Request) {
	productCode := r.PathValue("code")
	if productCode == "" {
		http.Error(w, "Product code is required", http.StatusBadRequest)
		return
	}

	product, err := h.service.Fetch(productCode)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if product == nil {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	response := MapToProductDetailDto(product)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *CatalogHandler) extractPaginationParams(r *http.Request) (offset *uint, limit *uint, err error) {
	queryParams := r.URL.Query()

	offset, err = parseQueryParamInt(queryParams.Get("offset"))
	if err != nil {
		return nil, nil, err
	}

	limit, err = parseQueryParamInt(queryParams.Get("limit"))
	if err != nil {
		return nil, nil, err
	}

	return offset, limit, nil
}

// parseQueryParamInt parses a query parameter string into a non-negative integer.
// Returns 0 if the string is empty, or an error if the value is invalid or negative.
func parseQueryParamInt(param string) (*uint, error) {
	if param == "" {
		return nil, nil
	}

	val, err := strconv.Atoi(param)
	if err != nil {
		return nil, err
	}

	uval := uint(val)
	return &uval, nil
}

func (h *CatalogHandler) extractFilters(r *http.Request) (product.Criteria, error) {
	queryParams := r.URL.Query()

	var categoryCode *string
	var priceLessThan *float64

	categoryParam := queryParams.Get("category")
	if categoryParam != "" {
		categoryCode = &categoryParam
	}

	priceParam := queryParams.Get("price-lt")
	if priceParam != "" {
		value, err := strconv.ParseFloat(priceParam, 64)
		if err != nil {
			return product.Criteria{}, err
		}
		priceLessThan = &value
	}

	return product.Criteria{
		CategoryCode:  categoryCode,
		PriceLessThan: priceLessThan,
	}, nil
}
