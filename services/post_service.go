package services

import (
	"errors"

	"gorm.io/gorm"

	"blog-api/config"
	"blog-api/models"
)

type PostService struct{}

func NewPostService() *PostService {
	return &PostService{}
}

var (
	ErrPostNotFound = errors.New("post not found")
	ErrNotAuthor    = errors.New("you are not the author of this post")
)

// Create 创建文章
func (s *PostService) Create(userID uint, title, content string) (*models.Post, error) {
	post := &models.Post{
		Title:   title,
		Content: content,
		UserID:  userID,
	}
	if err := config.DB.Create(post).Error; err != nil {
		return nil, err
	}
	return post, nil
}

// List 获取所有文章
func (s *PostService) List() ([]models.Post, error) {
	var posts []models.Post
	err := config.DB.Preload("User").Order("created_at DESC").Find(&posts).Error
	return posts, err
}

// Get 获取单篇文章
func (s *PostService) Get(id uint) (*models.Post, error) {
	var post models.Post
	err := config.DB.Preload("User").First(&post, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPostNotFound
		}
		return nil, err
	}
	return &post, nil
}

// Update 更新文章（只有作者可操作）
func (s *PostService) Update(id, userID uint, title, content string) (*models.Post, error) {
	post, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if post.UserID != userID {
		return nil, ErrNotAuthor
	}

	post.Title = title
	post.Content = content
	if err := config.DB.Save(post).Error; err != nil {
		return nil, err
	}
	return post, nil
}

// Delete 删除文章（只有作者可操作）
func (s *PostService) Delete(id, userID uint) error {
	post, err := s.Get(id)
	if err != nil {
		return err
	}
	if post.UserID != userID {
		return ErrNotAuthor
	}

	// 事务：先删评论，再删文章
	return config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("post_id = ?", id).Delete(&models.Comment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Post{}, id).Error
	})
}
