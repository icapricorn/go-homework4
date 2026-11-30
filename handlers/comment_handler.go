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

type CommentHandler struct {
	svc *services.CommentService
}

func NewCommentHandler(svc *services.CommentService) *CommentHandler {
	return &CommentHandler{svc: svc}
}

type CommentRequest struct {
	Content string `json:"content" binding:"required"`
}

// Create 创建评论
func (h *CommentHandler) Create(c *gin.Context) {
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post id")
		return
	}

	var req CommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	userID := c.GetUint("userID")
	comment, err := h.svc.Create(userID, uint(postID), req.Content)
	if err != nil {
		if errors.Is(err, services.ErrCommentPostNotFound) {
			utils.NotFound(c, "Post not found")
			return
		}
		middleware.Log.Errorf("create comment failed: %v", err)
		utils.InternalError(c, "Failed to create comment")
		return
	}

	utils.Success(c, http.StatusCreated, comment)
}

// ListByPost 获取某篇文章的所有评论
func (h *CommentHandler) ListByPost(c *gin.Context) {
	postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid post id")
		return
	}

	comments, err := h.svc.ListByPost(uint(postID))
	if err != nil {
		middleware.Log.Errorf("list comments failed: %v", err)
		utils.InternalError(c, "Failed to fetch comments")
		return
	}

	utils.Success(c, http.StatusOK, comments)
}
