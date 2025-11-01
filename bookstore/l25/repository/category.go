package repository

import (
	"bookstore/global"
	"bookstore/model"

	"gorm.io/gorm"
)

// CategoryDAO 分类数据访问对象
type CategoryDAO struct {
	db *gorm.DB
}

// NewCategoryDAO 创建新的分类DAO实例
func NewCategoryDAO() *CategoryDAO {
	return &CategoryDAO{
		db: global.GetDB(),
	}
}

// GetAllCategories 获取所有分类
func (c *CategoryDAO) GetAllCategories() ([]*model.Category, error) {
	var categories []*model.Category
	err := c.db.Debug().Find(&categories).Error
	return categories, err
}
