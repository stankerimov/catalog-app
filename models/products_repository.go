package models

import (
	"gorm.io/gorm"
)

// ProductsRepository defines the interface for product operations.
type ProductsRepository interface {
	GetAllProducts() ([]Product, error)
	GetProductByCode(code string) (*Product, error)
	GetProductsWithFilters(filters ProductFilters) ([]Product, int64, error)
}

// ProductFilters contains filtering and pagination options.
type ProductFilters struct {
	CategoryCode  *string
	PriceLessThan *float64
	Offset        int
	Limit         int
}

type productsRepository struct {
	db *gorm.DB
}

// NewProductsRepository creates a new products repository.
func NewProductsRepository(db *gorm.DB) ProductsRepository {
	return &productsRepository{
		db: db,
	}
}

func (r *productsRepository) GetAllProducts() ([]Product, error) {
	var products []Product
	if err := r.db.Preload("Category").Preload("Variants").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *productsRepository) GetProductByCode(code string) (*Product, error) {
	var product Product
	if err := r.db.Preload("Category").Preload("Variants").Where("code = ?", code).First(&product).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productsRepository) GetProductsWithFilters(filters ProductFilters) ([]Product, int64, error) {
	// Build base query for counting
	countQuery := r.db.Model(&Product{})

	// Build query for fetching with preloads
	query := r.db.Model(&Product{}).Preload("Category")

	// Apply filters
	if filters.CategoryCode != nil {
		joinClause := "JOIN categories ON products.category_id = categories.id"
		countQuery = countQuery.Joins(joinClause).Where("categories.code = ?", *filters.CategoryCode)
		query = query.Joins(joinClause).Where("categories.code = ?", *filters.CategoryCode)
	}

	if filters.PriceLessThan != nil {
		countQuery = countQuery.Where("price < ?", *filters.PriceLessThan)
		query = query.Where("price < ?", *filters.PriceLessThan)
	}

	// Get total count
	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and fetch products
	var products []Product
	if err := query.Offset(filters.Offset).Limit(filters.Limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}
