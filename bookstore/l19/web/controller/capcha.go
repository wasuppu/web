package controller

import (
	"bookstore/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CaptchaController 验证码控制器
type CaptchaController struct {
	CaptchaService *service.CaptchaService
}

// NewCaptchaController 创建新的验证码控制器实例
func NewCaptchaController() *CaptchaController {
	return &CaptchaController{
		CaptchaService: service.NewCaptchaService(),
	}
}

// GenerateCaptcha 生成验证码
func (c *CaptchaController) GenerateCaptcha(ctx *gin.Context) {
	// 生成验证码
	captchaResponse, err := c.CaptchaService.GenerateCaptcha()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "生成验证码失败",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"data":    captchaResponse,
		"message": "验证码生成成功",
	})
}
