package controller

import (
	"bookstore/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CategoryController 分类控制器
type CategoryController struct {
	CategoryService *service.CategoryService
}

// NewCategoryController 创建新的分类控制器实例
func NewCategoryController() *CategoryController {
	return &CategoryController{
		CategoryService: service.NewCategoryService(),
	}
}

// GetCategories 获取所有分类
func (c *CategoryController) GetCategories(ctx *gin.Context) {
	categories, err := c.CategoryService.GetAllCategories()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "获取分类列表失败",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    categories,
		"message": "获取分类列表成功",
	})
}
