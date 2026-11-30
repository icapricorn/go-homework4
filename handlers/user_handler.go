package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"blog-api/middleware"
	"blog-api/services"
	"blog-api/utils"
)

type UserHandler struct {
	svc *services.UserService
}

func NewUserHandler(svc *services.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email" binding:"required,email"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Register 处理用户注册
func (h *UserHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	user, err := h.svc.Register(req.Username, req.Password, req.Email)
	if err != nil {
		if errors.Is(err, services.ErrUserExists) {
			utils.Error(c, http.StatusConflict, err.Error())
			return
		}
		middleware.Log.Errorf("register failed: %v", err)
		utils.InternalError(c, "Failed to create user")
		return
	}

	utils.Success(c, http.StatusCreated, user.ToResponse())
}

// Login 处理用户登录
func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	token, user, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCreds) {
			utils.Unauthorized(c, "Invalid username or password")
			return
		}
		middleware.Log.Errorf("login failed: %v", err)
		utils.InternalError(c, "Login failed")
		return
	}

	utils.Success(c, http.StatusOK, gin.H{
		"token": token,
		"user":  user.ToResponse(),
	})
}

// Me 获取当前登录用户信息
func (h *UserHandler) Me(c *gin.Context) {
	userID, _ := c.Get("userID")
	username, _ := c.Get("username")
	utils.Success(c, http.StatusOK, gin.H{
		"id":       userID,
		"username": username,
	})
}
