package controller

import (
	"bookstore/service"

	"github.com/gin-gonic/gin"
)

type CaptchaController struct {
	CaptchaService *service.CaptchaService
}

func NewCaptchaController() *CaptchaController {
	return &CaptchaController{
		CaptchaService: service.NewCaptchaService(),
	}
}

// GenerateCaptcha 生成验证码
// http://localhost:8080/api/v1/captcha/generate
func (cpc *CaptchaController) GenerateCaptcha(c *gin.Context) {
	// 生成验证码逻辑
	// captchaService := service.NewCaptchaService()
	captchaResponse, err := cpc.CaptchaService.GenerateCaptcha()
	if err != nil {
		c.JSON(500, gin.H{
			"code":  -1,
			"error": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 0,
		"data": gin.H{
			"captcha_id":    captchaResponse.CaptchaID,
			"captcha_image": captchaResponse.CaptchaBase64,
		},
		"message": "验证码生成成功",
	})
}
