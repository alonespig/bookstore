package controller

import (
	"bookstore/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type FavoriteController struct {
	favoriteService *service.FavoriteService
}

func NewFavoriteController() *FavoriteController {
	return &FavoriteController{
		favoriteService: service.NewFavoriteService(),
	}
}

// AddFavorite 添加收藏
// http://localhost:8080/api/v1/favorites
func (fc *FavoriteController) AddFavorite(c *gin.Context) {
	// 添加收藏的逻辑
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{
			"code":    -1,
			"message": "请先登录",
		})
		return
	}
	bookID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"code":    -1,
			"message": "无效的书籍ID",
			"error":   err.Error(),
		})
		return
	}
	err = fc.favoriteService.AddFavorite(userID.(uint), uint(bookID))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "添加收藏失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "收藏添加成功",
	})
}

// RemoveFavorite 移除收藏
// http://localhost:8080/api/v1/favorites/1
func (fc *FavoriteController) RemoveFavorite(c *gin.Context) {
	// 移除收藏的逻辑
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{
			"code":    -1,
			"message": "请先登录",
		})
		return
	}
	bookID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"code":    -1,
			"message": "无效的书籍ID",
			"error":   err.Error(),
		})
		return
	}
	err = fc.favoriteService.RemoveFavorite(userID.(uint), uint(bookID))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "移除收藏失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "收藏移除成功",
	})
}

// GetFavoriteList 获取收藏列表
// http://localhost:8080/api/v1/favorites?page=1&page_size=10&time_filter=all
func (fc *FavoriteController) GetFavoriteList(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{
			"code":    -1,
			"message": "请先登录",
		})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	timeFilter := c.DefaultQuery("time_filter", "all")

	favorites, total, err := fc.favoriteService.GetFavoriteList(userID.(uint), page, pageSize, timeFilter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "获取收藏列表失败",
			"error":   err.Error(),
		})
		return
	}
	totalPages := (total + int64(pageSize) - 1) / int64(pageSize)

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取收藏列表成功",
		"data": gin.H{
			"favorites":    favorites,
			"total":        total,
			"total_page":   totalPages,
			"current_page": page,
		},
	})
}

// GetUserFavoriteCount 获取用户收藏数量
// http://localhost:8080/api/v1/favorites/count
func (fc *FavoriteController) GetUserFavoriteCount(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{
			"code":    -1,
			"message": "请先登录",
		})
		return
	}
	count, err := fc.favoriteService.GetUserFavoriteCount(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "获取收藏数量失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "获取收藏数量成功",
		"data": gin.H{
			"count": count,
		},
	})
}

// CheckFavorited 检查是否收藏
// http://localhost:8080/api/v1/favorites/1
func (fc *FavoriteController) CheckFavorited(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(401, gin.H{
			"code":    -1,
			"message": "请先登录",
		})
		return
	}
	bookID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{
			"code":    -1,
			"message": "无效的书籍ID",
			"error":   err.Error(),
		})
		return
	}

	isFavorited, err := fc.favoriteService.IsFavorited(userID.(uint), uint(bookID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "检查收藏状态失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"is_favorited": isFavorited,
		},
	})
}
