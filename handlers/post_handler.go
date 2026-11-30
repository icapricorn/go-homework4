package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"blog-api/middleware"
	"blog-api/services"
	"blog-api/utils"
)

type PostHandler struct {
	svc *services.PostService
}

func NewPostHandler(svc *services.PostService) *PostHandler {
	return &PostHandler{svc: svc}
}

type PostRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

// Create 创建文章
func (h *PostHandler) Create(c *gin.Context) {
	var req PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	userID := c.GetUint("userID")

	post, err := h.svc.Create(userID, req.Title, req.Content)
	if err != nil {
		middleware.Log.Errorf("create post failed: %v", err)
		utils.InternalError(c, "Failed to create post")
		return
	}

	utils.Success(c, http.StatusCreated, post)
}

// List 获取文章列表
func (h *PostHandler) List(c *gin.Context) {
	posts, err := h.svc.List()
	if err != nil {
		middleware.Log.Errorf("list posts failed: %v", err)
		utils.InternalError(c, "Failed to fetch posts")
		return
	}

	utils.Success(c, http.StatusOK, posts)
}

// Get 获取单篇文章
func (h *PostHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post id")
		return
	}

	post, err := h.svc.Get(uint(id))
	if err != nil {
		if errors.Is(err, services.ErrPostNotFound) {
			utils.NotFound(c, "Post not found")
			return
		}
		middleware.Log.Errorf("get post failed: %v", err)
		utils.InternalError(c, "Failed to fetch post")
		return
	}

	utils.Success(c, http.StatusOK, post)
}

// Update 更新文章
func (h *PostHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post id")
		return
	}

	var req PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	userID := c.GetUint("userID")
	post, err := h.svc.Update(uint(id), userID, req.Title, req.Content)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrPostNotFound):
			utils.NotFound(c, "Post not found")
		case errors.Is(err, services.ErrNotAuthor):
			utils.Forbidden(c, err.Error())
		default:
			middleware.Log.Errorf("update post failed: %v", err)
			utils.InternalError(c, "Failed to update post")
		}
		return
	}

	utils.Success(c, http.StatusOK, post)
}

// Delete 删除文章
func (h *PostHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post id")
		return
	}

	userID := c.GetUint("userID")
	if err := h.svc.Delete(uint(id), userID); err != nil {
		switch {
		case errors.Is(err, services.ErrPostNotFound):
			utils.NotFound(c, "Post not found")
		case errors.Is(err, services.ErrNotAuthor):
			utils.Forbidden(c, err.Error())
		default:
			middleware.Log.Errorf("delete post failed: %v", err)
			utils.InternalError(c, "Failed to delete post")
		}
		return
	}

	utils.Success(c, http.StatusOK, gin.H{"message": "Post deleted successfully"})
}
