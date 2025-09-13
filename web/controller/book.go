package controller

import (
	"bookstore/model"
	"bookstore/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BookController struct {
	BookService *service.BookService
}

func NewBookController() *BookController {
	return &BookController{
		BookService: service.NewBookService(),
	}
}

// GetHostBooks 获取热门书籍
// http://localhost:8080/api/v1/books/hot?limit=10
func (bc *BookController) GetHostBooks(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	books, err := bc.BookService.GetHotBooks(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "获取热门书籍失败",
			"error":   err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"code":    0,
		"data":    books,
		"message": "获取热门书籍成功",
	})

}

// GetNewBooks 获取最新书籍
// http://localhost:8080/api/v1/books/new?limit=10
func (bc *BookController) GetNewBooks(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	books, err := bc.BookService.GetNewBooks(limit)

	if err != nil {
		c.JSON(500, gin.H{
			"code":    -1,
			"message": "获取新书失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"code":    0,
		"data":    books,
		"message": "获取新书成功",
	})
}

// GetBookList 获取书籍列表
// http://localhost:8080/api/v1/books?page=1&page_size=12&category_id=1
func (bc *BookController) GetBookList(c *gin.Context) {
	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "12"))
	categoryID := c.DefaultQuery("category_id", "")

	// 调用服务层获取书籍列表
	var (
		books []*model.Book
		total int64
		err   error
	)
	if categoryID != "" {
		books, total, err = bc.BookService.GetBooksByCategory(categoryID, page, pageSize)
	} else {
		books, total, err = bc.BookService.GetBooksByPage(page, pageSize)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "获取书籍列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": gin.H{
			"books":      books,
			"total":      total,
			"page":       page,
			"page_size":  pageSize,
			"total_page": (total + int64(pageSize) - 1) / int64(pageSize),
		},
		"message": "获取书籍列表成功",
	})
}

// SearchBooks 搜索书籍
// http://localhost:8080/api/v1/books/search?q=book&page=1&page_size=12
func (bc *BookController) SearchBooks(c *gin.Context) {
	keyword := c.Query("q")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    -1,
			"message": "搜索关键词不能为空",
		})
		return
	}

	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "12"))

	books, total, err := bc.BookService.SearchBooks(keyword, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "搜索书籍列表失败",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"code": 0,
		"data": gin.H{
			"books":      books,
			"total":      total,
			"page":       page,
			"page_size":  pageSize,
			"total_page": (total + int64(pageSize) - 1) / int64(pageSize),
		},
		"message": "搜索书籍列表成功",
	})
}

// GetBookDetail 获取书籍详情
// http://localhost:8080/api/v1/books/1
func (bc *BookController) GetBookDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    -1,
			"message": "无效的书籍ID",
		})
		return
	}

	book, err := bc.BookService.GetBookByID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    -1,
			"message": "获取书籍详情失败",
			"error":   err.Error(),
		})
		return
	}
	if book == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    -1,
			"message": "书籍未找到",
		})
		return
	}

	c.JSON(200, gin.H{
		"code":    0,
		"data":    book,
		"message": "获取书籍详情成功",
	})
}
