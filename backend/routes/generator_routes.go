package routes

import (
	"github.com/akshay/obe-backend/controllers"
	"github.com/akshay/obe-backend/middleware"
	"github.com/gin-gonic/gin"
)

func SetupGeneratorRoutes(r *gin.Engine) {
	genGroup := r.Group("/api/generate")
	genGroup.Use(middleware.AuthMiddleware(), middleware.RequireRoles("admin", "teacher"))
	{
		genGroup.POST("/upload", controllers.UploadSyllabusFile)
		genGroup.POST("/questions", controllers.GenerateQuestions)
	}
}
