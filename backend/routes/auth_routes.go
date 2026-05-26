package routes

import (
	"github.com/akshay/obe-backend/controllers"
	"github.com/akshay/obe-backend/middleware"
	"github.com/gin-gonic/gin"
)

func SetupAuthRoutes(r *gin.Engine) {
	authGroup := r.Group("/api/auth")
	authGroup.Use(middleware.RateLimit(20))
	{
		authGroup.POST("/register", controllers.Register)
		authGroup.POST("/login", controllers.Login)
	}
}
