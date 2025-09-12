package service

import (
	"bookstore/global"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mojocn/base64Captcha"
)

type CaptchaService struct {
	store base64Captcha.Store
}

func NewCaptchaService() *CaptchaService {
	return &CaptchaService{
		store: base64Captcha.DefaultMemStore,
	}
}

type CaptchaResponse struct {
	CaptchaID     string `json:"captcha_id"`
	CaptchaBase64 string `json:"captcha_base64"`
}

func (c *CaptchaService) GenerateCaptcha() (*CaptchaResponse, error) {
	driver := base64Captcha.NewDriverDigit(
		80,
		240,
		4,
		0.7,
		80,
	)
	//生成验证码
	captcha := base64Captcha.NewCaptcha(driver, c.store)
	id, b64s, answer, err := captcha.Generate()
	if err != nil {
		return nil, err
	}

	//用到redis 存储图片验证码的有效性
	log.Println("图片验证码", answer)
	redisKey := fmt.Sprintf("captche:%s", id)

	err = global.RedisClient.Set(context.TODO(), redisKey, answer, 1*time.Minute).Err()

	if err != nil {
		return nil, err
	}

	return &CaptchaResponse{
		CaptchaID:     id,
		CaptchaBase64: b64s,
	}, nil
}

func (c *CaptchaService) VerifyCaptcha(captchaID, captchaValue string) bool {
	// 验证验证码逻辑
	if captchaID == "" || captchaValue == "" {
		return false
	}
	ctx := context.Background()
	redisKey := fmt.Sprintf("captche:%s", captchaID)
	storedValue, err := global.RedisClient.Get(ctx, redisKey).Result()
	if err != nil {
		return false
	}
	return storedValue == captchaValue
}
