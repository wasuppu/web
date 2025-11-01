package controller

import (
	"bookstore/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CarouselController struct {
	CarouselService *service.CarouselService
}

func NewCarouselController() *CarouselController {
	return &CarouselController{
		CarouselService: service.NewCarouselService(),
	}
}

// GetActiveCarousels 获取激活的轮播图
func (c *CarouselController) GetActiveCarousels(ctx *gin.Context) {
	carousels, err := c.CarouselService.GetActiveCarousels()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    1,
			"message": "获取轮播图失败",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取轮播图成功",
		"data":    carousels,
	})
}
