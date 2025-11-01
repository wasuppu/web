package repository

import (
	"bookstore/global"
	"bookstore/model"

	"gorm.io/gorm"
)

// CarouselDAO 轮播图数据访问对象
type CarouselDAO struct {
	db *gorm.DB
}

// NewCarouselDAO 创建新的轮播图DAO实例
func NewCarouselDAO() *CarouselDAO {
	return &CarouselDAO{
		db: global.GetDB(),
	}
}

// GetActiveCarousels 获取活跃的轮播图
func (c *CarouselDAO) GetActiveCarousels() ([]*model.Carousel, error) {
	var carousels []*model.Carousel
	err := c.db.Debug().Where("is_active = ?", true).Order("sort_order ASC").Find(&carousels).Error
	if err != nil {
		return nil, err
	}
	return carousels, err
}
