package httpapi

import (
	"net/http"

	"github.com/akshay/obe-backend/internal/config"
	"github.com/akshay/obe-backend/internal/domain"
	"github.com/akshay/obe-backend/internal/httpapi/handler"
	"github.com/akshay/obe-backend/internal/httpapi/middleware"
	"github.com/akshay/obe-backend/internal/security"
	"github.com/gin-gonic/gin"
)

// NewRouter assembles the HTTP engine with all middleware and routes.
func NewRouter(cfg config.Config, tokens *security.TokenManager, h *handler.Handlers) *gin.Engine {
	r := gin.New()
	r.Use(
		gin.Logger(),
		gin.Recovery(),
		middleware.SecurityHeaders(),
		middleware.RequestSizeLimit(cfg.MaxUploadBytes+(2<<20)),
		middleware.CORS(cfg.AllowedOrigins, cfg.IsRelease()),
	)
	r.MaxMultipartMemory = cfg.MaxUploadBytes

	r.GET("/ping", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "pong"}) })

	api := r.Group("/api")

	auth := api.Group("/auth")
	auth.Use(middleware.RateLimit(cfg.RateLimitPerMin))
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
	}

	authed := api.Group("")
	authed.Use(middleware.Auth(tokens))
	{
		staff := authed.Group("")
		staff.Use(middleware.RequireRoles(domain.RoleAdmin, domain.RoleTeacher))
		{
			staff.POST("/generate/questions", h.Generate)

			staff.GET("/papers", h.ListPapers)
			staff.GET("/papers/:paper_id", h.GetPaper)
			staff.PUT("/papers/:paper_id", h.UpdatePaper)

			staff.GET("/questions/paper/:paper_id", h.GetQuestions)
			staff.PUT("/questions/:id", h.UpdateQuestion)
			staff.DELETE("/questions/:id", h.DeleteQuestion)

			staff.GET("/export/pdf/:paper_id", h.ExportPDF)
			staff.GET("/export/excel/:paper_id", h.ExportExcel)
		}

		tmpl := authed.Group("/templates")
		{
			tmpl.GET("", h.ListTemplates)
			tmpl.GET("/:id", h.GetTemplate)
			tmpl.POST("", middleware.RequireRoles(domain.RoleAdmin), h.CreateTemplate)
			tmpl.PUT("/:id", middleware.RequireRoles(domain.RoleAdmin), h.UpdateTemplate)
			tmpl.DELETE("/:id", middleware.RequireRoles(domain.RoleAdmin), h.DeleteTemplate)
		}
	}

	return r
}
