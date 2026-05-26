package routes

import (
	"github.com/akshay/obe-backend/controllers"
	"github.com/akshay/obe-backend/middleware"
	"github.com/gin-gonic/gin"
)

func SetupExportRoutes(r *gin.Engine) {
	exportGroup := r.Group("/api/export")
	exportGroup.Use(middleware.AuthMiddleware(), middleware.RequireRoles("admin", "teacher"))
	{
		exportGroup.GET("/excel/:paper_id", controllers.ExportExcel)
		exportGroup.GET("/pdf/:paper_id", controllers.ExportPDF)
	}
}
