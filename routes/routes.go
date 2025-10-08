package routes

import (
	"github.com/leiquan09-lang/go_bolg/controllers"
	"github.com/leiquan09-lang/go_bolg/middleware"
	"github.com/leiquan09-lang/go_bolg/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(db *gorm.DB) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.ErrorHandler())

	authController := &controllers.AuthController{DB: db}
	postController := &controllers.PostController{DB: db}
	commentController := &controllers.CommentController{DB: db}

	api := r.Group("/api")
	{
		// 公开接口
		api.POST("/register", authController.Register)
		api.POST("/login", authController.Login)
		api.GET("/posts", postController.GetPosts)
		api.GET("/posts/:id", postController.GetPost)
		api.GET("/posts/:id/comments", commentController.GetComments)

		// 需要认证的接口
		authorized := api.Group("/")
		authorized.Use(middleware.JWTMiddleware(func(tokenStr string) (interface{}, error) {
			return utils.ParseToken(tokenStr)
		}))
		{
			middleware.ErrorHandler()
			authorized.POST("/posts", postController.CreatePost)
			authorized.PUT("/posts/:id", postController.UpdatePost)
			authorized.DELETE("/posts/:id", postController.DeletePost)
			authorized.POST("/posts/:id/comments", commentController.CreateComment)
		}
	}

	return r
}
