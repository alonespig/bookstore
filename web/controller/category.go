package controller

import (
    "bookstore/model"
    "bookstore/service"
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
)

// CategoryController 分类控制器
type CategoryController struct {
    Service *service.CategoryService
}

func NewCategoryController() *CategoryController {
    return &CategoryController{Service: service.NewCategoryService()}
}

// List 获取分类列表（分页/仅激活）
// http://localhost:8080/api/v1/categories?page=1&page_size=50&only_active=true
func (cc *CategoryController) List(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
    onlyActive := c.DefaultQuery("only_active", "true") != "false"

    list, total, err := cc.Service.List(page, pageSize, onlyActive)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "message": "获取分类失败", "error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{
        "code": 0,
        "data": gin.H{
            "categories": list,
            "total":      total,
            "page":       page,
            "page_size":  pageSize,
        },
        "message": "获取分类成功",
    })
}

// Create 创建分类（后台）
// http://localhost:8080/api/v1/categories
func (cc *CategoryController) Create(c *gin.Context) {
    var req model.Category
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"code": -1, "message": "参数错误", "error": err.Error()})
        return
    }
    if err := cc.Service.Create(&req); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "message": "创建失败", "error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"code": 0, "message": "创建成功", "data": req})
}

// Update 更新分类（后台）
// http://localhost:8080/api/v1/categories/1
func (cc *CategoryController) Update(c *gin.Context) {
    var req model.Category
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"code": -1, "message": "参数错误", "error": err.Error()})
        return
    }
    if req.ID == 0 {
        c.JSON(http.StatusBadRequest, gin.H{"code": -1, "message": "缺少ID"})
        return
    }
    if err := cc.Service.Update(&req); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "message": "更新失败", "error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

// Delete 删除分类（后台）
// http://localhost:8080/api/v1/categories/1
func (cc *CategoryController) Delete(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    if id <= 0 {
        c.JSON(http.StatusBadRequest, gin.H{"code": -1, "message": "无效ID"})
        return
    }
    if err := cc.Service.Delete(id); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "message": "删除失败", "error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}


