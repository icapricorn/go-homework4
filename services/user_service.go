package services

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"blog-api/config"
	"blog-api/models"
	"blog-api/utils"
)

type UserService struct{}

func NewUserService() *UserService {
	return &UserService{}
}

var (
	ErrUserExists   = errors.New("username or email already exists")
	ErrInvalidCreds = errors.New("invalid username or password")
)

// Register 用户注册
func (s *UserService) Register(username, password, email string) (*models.User, error) {
	// 检查是否已存在
	var count int64
	config.DB.Model(&models.User{}).
		Where("username = ? OR email = ?", username, email).
		Count(&count)
	if count > 0 {
		return nil, ErrUserExists
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Username: username,
		Password: string(hashed),
		Email:    email,
	}

	if err := config.DB.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// Login 用户登录，返回 token
func (s *UserService) Login(username, password string) (string, *models.User, error) {
	var user models.User
	if err := config.DB.Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, ErrInvalidCreds
		}
		return "", nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, ErrInvalidCreds
	}

	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		return "", nil, err
	}

	return token, &user, nil
}
