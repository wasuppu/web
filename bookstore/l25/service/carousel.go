package service

import (
	"bookstore/model"
	"bookstore/repository"
)

type CarouselService struct {
	CarouselDB *repository.CarouselDAO
}

func NewCarouselService() *CarouselService {
	return &CarouselService{
		CarouselDB: repository.NewCarouselDAO(),
	}
}

// GetActiveCarousels 获取激活的轮播图
func (c *CarouselService) GetActiveCarousels() ([]*model.Carousel, error) {
	return c.CarouselDB.GetActiveCarousels()
}
