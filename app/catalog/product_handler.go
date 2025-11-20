package catalog

import (
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type ProductDetailsResponse struct {
	Code     string              `json:"code"`
	Price    float64             `json:"price"`
	Category *CategoryResponse   `json:"category,omitempty"`
	Variants []VariantResponse   `json:"variants"`
}

type VariantResponse struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type ProductHandler struct {
	repo models.ProductsRepository
}

func NewProductHandler(r models.ProductsRepository) *ProductHandler {
	return &ProductHandler{
		repo: r,
	}
}

func (h *ProductHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "product code is required")
		return
	}

	product, err := h.repo.GetProductByCode(code)
	if err != nil {
		api.ErrorResponse(w, http.StatusNotFound, "product not found")
		return
	}

	// Map variants with price inheritance
	variants := make([]VariantResponse, len(product.Variants))
	for i, v := range product.Variants {
		price := product.Price
		if !v.Price.IsZero() {
			price = v.Price
		}
		variants[i] = VariantResponse{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: price.InexactFloat64(),
		}
	}

	response := ProductDetailsResponse{
		Code:     product.Code,
		Price:    product.Price.InexactFloat64(),
		Variants: variants,
	}

	if product.Category != nil {
		response.Category = &CategoryResponse{
			Code: product.Category.Code,
			Name: product.Category.Name,
		}
	}

	api.OKResponse(w, response)
}

