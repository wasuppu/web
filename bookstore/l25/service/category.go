package service

import (
	"bookstore/model"
	"bookstore/repository"
)

// CategoryService 分类服务
type CategoryService struct {
	CategoryDAO *repository.CategoryDAO
}

// NewCategoryService 创建新的分类服务实例
func NewCategoryService() *CategoryService {
	return &CategoryService{
		CategoryDAO: repository.NewCategoryDAO(),
	}
}

// GetAllCategories 获取所有分类
func (c *CategoryService) GetAllCategories() ([]*model.Category, error) {
	return c.CategoryDAO.GetAllCategories()
}
