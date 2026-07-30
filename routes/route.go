package routes

import (
	"go-rest-api/controllers"
	"go-rest-api/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func Route(r *gin.Engine, db *gorm.DB, redis *redis.Client) {
	apiVersion := r.Group("/api/v1")

	authController := controllers.NewAuthController(db)
	userController := controllers.NewUserController(db, redis)

	authGroup := apiVersion.Group("/auth")
	authGroup.POST("/register", authController.Register)
	authGroup.POST("/login", authController.Login)

	userGroup := apiVersion.Group("/user")
	userGroup.Use(middleware.AuthMiddleware(db))
	userGroup.GET("/detail", userController.User)
	userGroup.GET("/list", userController.GetAllUser)

	userGroup.PUT("/update", userController.UpdateUser)
	userGroup.DELETE("/delete/:id", userController.DeleteUser)

	userGroup.GET("/posts/:id", userController.GetUserPosts)
}
