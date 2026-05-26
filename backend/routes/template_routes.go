package routes

import (
	"github.com/akshay/obe-backend/controllers"
	"github.com/akshay/obe-backend/middleware"
	"github.com/gin-gonic/gin"
)

func SetupTemplateRoutes(r *gin.Engine) {
	// Protected template routes
	templateGroup := r.Group("/api/templates")
	templateGroup.Use(middleware.AuthMiddleware())
	{
		templateGroup.GET("/", controllers.GetTemplates)
		templateGroup.GET("/:id", controllers.GetTemplateByID)
		templateGroup.POST("/", middleware.RequireRoles("admin"), controllers.CreateTemplate)
		templateGroup.PUT("/:id", middleware.RequireRoles("admin"), controllers.UpdateTemplate)
		templateGroup.DELETE("/:id", middleware.RequireRoles("admin"), controllers.DeleteTemplate)
	}
}
