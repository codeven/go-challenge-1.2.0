package categories

import (
	"encoding/json"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/internal/category"
)

type CategoriesHandler struct {
	service category.Service
}

func NewCategoriesHandler(srv category.Service) *CategoriesHandler {
	return &CategoriesHandler{service: srv}
}

func (h *CategoriesHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.Find()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return all the categories as a JSON response
	categoryResponse := make([]CategoryItemResponse, len(categories))
	for i, c := range categories {
		categoryResponse[i] = MapToCategoryDto(&c)
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(categoryResponse); err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
}

func (h *CategoriesHandler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req CategoryCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	newCategory := MapToCategoryModel(&req)

	if err := h.service.Create(&newCategory); err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusCreated)
}
