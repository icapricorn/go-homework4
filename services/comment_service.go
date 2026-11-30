package services

import (
	"errors"

	"gorm.io/gorm"

	"blog-api/config"
	"blog-api/models"
)

type CommentService struct{}

func NewCommentService() *CommentService {
	return &CommentService{}
}

var (
	ErrCommentPostNotFound = errors.New("post not found")
)

// Create 创建评论
func (s *CommentService) Create(userID, postID uint, content string) (*models.Comment, error) {
	// 检查文章是否存在
	var count int64
	config.DB.Model(&models.Post{}).Where("id = ?", postID).Count(&count)
	if count == 0 {
		return nil, ErrCommentPostNotFound
	}

	comment := &models.Comment{
		Content: content,
		UserID:  userID,
		PostID:  postID,
	}
	if err := config.DB.Create(comment).Error; err != nil {
		return nil, err
	}

	// 预加载 User 信息
	config.DB.Preload("User").First(comment, comment.ID)
	return comment, nil
}

// ListByPost 获取某篇文章的所有评论
func (s *CommentService) ListByPost(postID uint) ([]models.Comment, error) {
	var comments []models.Comment
	err := config.DB.Preload("User").
		Where("post_id = ?", postID).
		Order("created_at ASC").
		Find(&comments).Error
	if err != nil {
		return nil, err
	}
	return comments, nil
}

var _ = gorm.ErrRecordNotFound // 保留引用
