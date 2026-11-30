package routes

import (
	"github.com/gin-gonic/gin"

	"blog-api/handlers"
	"blog-api/middleware"
	"blog-api/services"
)

func SetupRouter() *gin.Engine {
	r := gin.New()

	// 全局中间件
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	// 依赖注入
	userSvc := services.NewUserService()
	postSvc := services.NewPostService()
	commentSvc := services.NewCommentService()

	userHandler := handlers.NewUserHandler(userSvc)
	postHandler := handlers.NewPostHandler(postSvc)
	commentHandler := handlers.NewCommentHandler(commentSvc)

	// API v1
	api := r.Group("/api/v1")

	// 公开路由
	auth := api.Group("/auth")
	{
		auth.POST("/register", userHandler.Register)
		auth.POST("/login", userHandler.Login)
	}

	// 需要认证的路由
	authRequired := api.Group("")
	authRequired.Use(middleware.Auth())
	{
		authRequired.GET("/me", userHandler.Me)

		// 文章
		posts := authRequired.Group("/posts")
		{
			posts.POST("", postHandler.Create)
			posts.PUT("/:id", postHandler.Update)
			posts.DELETE("/:id", postHandler.Delete)

			// 评论（创建需要认证）
			posts.POST("/:id/comments", commentHandler.Create)
		}
	}

	// 公开读取文章和评论
	api.GET("/posts", postHandler.List)
	api.GET("/posts/:id", postHandler.Get)
	api.GET("/posts/:id/comments", commentHandler.ListByPost)

	return r
}
