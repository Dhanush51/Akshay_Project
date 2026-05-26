package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/akshay/obe-backend/config"
	"github.com/akshay/obe-backend/middleware"
	"github.com/akshay/obe-backend/models"
	"github.com/akshay/obe-backend/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using OS env vars")
	}

	// Initialize Database Configuration
	config.ConnectDB()

	// Set Gin mode
	mode := os.Getenv("GIN_MODE")
	if mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Seed bootstrap data after DB and runtime mode are known.
	seedDatabase()

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.SecurityHeaders(), middleware.RequestSizeLimit(12<<20))
	r.MaxMultipartMemory = 10 << 20
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatal("Failed to configure trusted proxies:", err)
	}

	// CORS setup. In release, configure ALLOWED_ORIGIN with a comma-separated allowlist.
	r.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		allowedOrigin := resolveAllowedOrigin(origin)
		if allowedOrigin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			c.Writer.Header().Set("Vary", "Origin")
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
			c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
			c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
		}
		if c.Request.Method == http.MethodOptions {
			if allowedOrigin == "" {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Setup Routes
	routes.SetupAuthRoutes(r)
	routes.SetupTemplateRoutes(r)
	routes.SetupGeneratorRoutes(r)
	routes.SetupEditorRoutes(r)
	routes.SetupExportRoutes(r)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	r.Run(":" + port)
}

func seedDatabase() {
	if config.DB == nil {
		log.Fatal("database is not initialized")
	}

	adminPassword := os.Getenv("SEED_ADMIN_PASSWORD")
	if adminPassword == "" && gin.Mode() != gin.ReleaseMode {
		adminPassword = "admin123"
	}
	seedUser("System Admin", "admin@demo.com", adminPassword, "admin")

	testPassword := os.Getenv("SEED_TEST_PASSWORD")
	if testPassword == "" && gin.Mode() != gin.ReleaseMode {
		testPassword = "Test@12345"
	}
	seedUser("Test Teacher", "teacher@test.com", testPassword, "teacher")

	var dummyTemplate models.Template
	if err := config.DB.Where("name = ?", "Standard Class 10 Midterm").First(&dummyTemplate).Error; err != nil {
		dummyTemplate = models.Template{
			Name:          "Standard Class 10 Midterm",
			Description:   "Midterm pattern: Section A (10x1 marks), Section B (5x2 marks)",
			TotalMarks:    20,
			AllottedTime:  60,
			StructureJSON: `{"sections": [{"name": "Section A", "type": "MCQ", "count": 10, "marks_per_question": 1}, {"name": "Section B", "type": "Short Answer", "count": 5, "marks_per_question": 2}]}`,
		}
		config.DB.Create(&dummyTemplate)
		log.Println("Seeded Sample Template: Standard Class 10 Midterm")
	}
}

func seedUser(name, email, password, role string) {
	if password == "" {
		log.Printf("Skipping seed user %s; password env var is not set", email)
		return
	}

	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err == nil {
		return
	}

	user = models.User{
		Name:  name,
		Email: email,
		Role:  role,
	}
	if err := user.HashPassword(password); err != nil {
		log.Printf("Failed to hash seed user password for %s: %v", email, err)
		return
	}
	if err := config.DB.Create(&user).Error; err != nil {
		log.Printf("Failed to seed user %s: %v", email, err)
		return
	}
	log.Printf("Seeded %s account: %s", role, email)
}

func resolveAllowedOrigin(origin string) string {
	if origin == "" {
		return ""
	}

	allowed := os.Getenv("ALLOWED_ORIGIN")
	if allowed != "" {
		for _, item := range strings.Split(allowed, ",") {
			item = strings.TrimSpace(item)
			if item == origin {
				return origin
			}
		}
		return ""
	}

	if gin.Mode() != gin.ReleaseMode && (strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:")) {
		return origin
	}

	return ""
}
