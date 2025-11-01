package controller

import (
	"bookstore/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// BookController 书籍控制器
type BookController struct {
	BookService *service.BookService
}

// NewBookController 创建新的书籍控制器实例
func NewBookController() *BookController {
	return &BookController{
		BookService: service.NewBookService(),
	}
}

// GetHotBooks 获取热销书籍
func (b *BookController) GetHotBooks(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "5"))

	books, err := b.BookService.GetHotBooks(limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "获取热销书籍失败",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    books,
		"message": "获取热销书籍成功",
	})
}

// GetNewBooks 获取新书
func (b *BookController) GetNewBooks(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "5"))

	books, err := b.BookService.GetNewBooks(limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "获取新书失败",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    books,
		"message": "获取新书成功",
	})
}
