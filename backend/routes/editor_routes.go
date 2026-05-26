package routes

import (
	"github.com/akshay/obe-backend/controllers"
	"github.com/akshay/obe-backend/middleware"
	"github.com/gin-gonic/gin"
)

func SetupEditorRoutes(r *gin.Engine) {
	qGroup := r.Group("/api/questions")
	qGroup.Use(middleware.AuthMiddleware(), middleware.RequireRoles("admin", "teacher"))
	{
		qGroup.GET("/paper/:paper_id", controllers.GetQuestionsByPaper)
		qGroup.PUT("/:id", controllers.UpdateQuestion)
		qGroup.DELETE("/:id", controllers.DeleteQuestion)
		qGroup.POST("/refresh", controllers.RefreshQuestionOrAnswer)
	}
}
