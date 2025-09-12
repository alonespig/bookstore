package router

import (
	"bookstore/web/controller"
	"bookstore/web/middleware"

	"github.com/gin-gonic/gin"
)

func InitRoute() *gin.Engine {
	r := gin.Default()
	// r.GET("/test", func(c *gin.Context) {
	// 	c.JSON(http.StatusOK, gin.H{
	// 		"data": "hello",
	// 	})
	// })

	// CORS 中间件
	r.Use(func(c *gin.Context) {
		// 允许跨域的域名，这里 * 表示所有
		c.Header("Access-Control-Allow-Origin", "*")

		// 允许的请求方法
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		// 允许的请求头
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		// 暴露给前端的响应头（有些 header 默认前端拿不到）
		c.Header("Access-Control-Expose-Headers", "Content-Length")

		// 是否允许发送 Cookie
		c.Header("Access-Control-Allow-Credentials", "true")

		// 处理预检请求（OPTIONS 请求）
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		// 继续后续处理
		c.Next()
	})

	userController := controller.NewUserController()
	captchaController := controller.NewCaptchaController()
	bookController := controller.NewBookController()
	favoriteController := controller.NewFavoriteController()
	orderController := controller.NewOrderController()
	categoryController := controller.NewCategoryController()

	v1 := r.Group("/api/v1")
	{
		user := v1.Group("/user")
		{
			user.POST("/register", userController.UserRegister)
			user.POST("/login", userController.UserLogin)
		}
		auth := user.Group("")
		{
			auth.Use(middleware.JWTAuthMiddleware())
			{
				auth.GET("/profile", userController.GetUserProfile)
				auth.PUT("/profile", userController.UpdateUserProfile)
				auth.DELETE("/logout", userController.UserLogout)
			}
		}

		book := v1.Group("/book")
		{
			book.GET("/hot", bookController.GetHostBooks)
			book.GET("/new", bookController.GetNewBooks)
			book.GET("/list", bookController.GetBookList)
			book.GET("/search", bookController.SearchBooks)
			book.GET("/detail/:id", bookController.GetBookDetail)
		}

		favorite := v1.Group("/favorite")
		favorite.Use(middleware.JWTAuthMiddleware())
		{
			favorite.POST("/:id", favoriteController.AddFavorite)
			favorite.DELETE("/:id", favoriteController.RemoveFavorite)
			favorite.GET("/list", favoriteController.GetFavoriteList)
			favorite.GET("/count", favoriteController.GetUserFavoriteCount)
			favorite.GET("/:id/check", favoriteController.CheckFavorited)
		}
		order := v1.Group("/order")
		order.Use(middleware.JWTAuthMiddleware())
		{
			order.POST("/create", orderController.CreateOrder)
			order.GET("/list", orderController.GetOrderList)
			order.POST("/:id/pay", orderController.PayOrder)
		}
	}

	captcha := v1.Group("/captcha")
	{
		captcha.GET("/generate", captchaController.GenerateCaptcha)
	}

	// 分类接口（公开获取列表；后台增删改可走独立的管理路由，后续扩展）
	category := v1.Group("/category")
	{
		category.GET("/list", categoryController.List)
	}

	// 管理端分类接口（需要认证）
	admin := v1.Group("/admin")
	admin.Use(middleware.JWTAuthMiddleware())
	{
		cat := admin.Group("/category")
		{
			cat.POST("/create", categoryController.Create)
			cat.PUT("/update", categoryController.Update)
			cat.DELETE("/:id", categoryController.Delete)
		}
	}

	return r
}
