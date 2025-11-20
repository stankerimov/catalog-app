package catalog

import (
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type CatalogResponse struct {
	Products []ProductResponse `json:"products"`
	Total    int64             `json:"total"`
}

type ProductResponse struct {
	Code     string            `json:"code"`
	Price    float64           `json:"price"`
	Category *CategoryResponse `json:"category,omitempty"`
}

type CategoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type CatalogHandler struct {
	repo models.ProductsRepository
}

func NewCatalogHandler(r models.ProductsRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	// Parse pagination parameters
	offset := 0
	limit := 10

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if parsed, err := strconv.Atoi(offsetStr); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil {
			if parsed < 1 {
				limit = 1
			} else if parsed > 100 {
				limit = 100
			} else {
				limit = parsed
			}
		}
	}

	// Parse filters
	var categoryCode *string
	if catCode := r.URL.Query().Get("category"); catCode != "" {
		categoryCode = &catCode
	}

	var priceLessThan *float64
	if priceStr := r.URL.Query().Get("price_less_than"); priceStr != "" {
		if parsed, err := strconv.ParseFloat(priceStr, 64); err == nil && parsed > 0 {
			priceLessThan = &parsed
		}
	}

	// Build filters
	filters := models.ProductFilters{
		CategoryCode:  categoryCode,
		PriceLessThan: priceLessThan,
		Offset:        offset,
		Limit:         limit,
	}

	// Fetch products
	products, total, err := h.repo.GetProductsWithFilters(filters)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Map response
	productResponses := make([]ProductResponse, len(products))
	for i, p := range products {
		productResponses[i] = ProductResponse{
			Code:  p.Code,
			Price: p.Price.InexactFloat64(),
		}
		if p.Category != nil {
			productResponses[i].Category = &CategoryResponse{
				Code: p.Category.Code,
				Name: p.Category.Name,
			}
		}
	}

	response := CatalogResponse{
		Products: productResponses,
		Total:    total,
	}

	api.OKResponse(w, response)
}
