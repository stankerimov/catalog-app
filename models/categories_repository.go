package models

import (
	"gorm.io/gorm"
)

// CategoriesRepository defines the interface for category operations.
type CategoriesRepository interface {
	GetAllCategories() ([]Category, error)
	GetCategoryByCode(code string) (*Category, error)
	CreateCategory(category *Category) error
}

type categoriesRepository struct {
	db *gorm.DB
}

// NewCategoriesRepository creates a new categories repository.
func NewCategoriesRepository(db *gorm.DB) CategoriesRepository {
	return &categoriesRepository{
		db: db,
	}
}

func (r *categoriesRepository) GetAllCategories() ([]Category, error) {
	var categories []Category
	if err := r.db.Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *categoriesRepository) GetCategoryByCode(code string) (*Category, error) {
	var category Category
	if err := r.db.Where("code = ?", code).First(&category).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *categoriesRepository) CreateCategory(category *Category) error {
	return r.db.Create(category).Error
}

