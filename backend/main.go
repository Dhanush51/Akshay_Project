// Command obe-backend is the OBE Question Paper Studio API server.
//
// Architecture (clean / layered):
//
//	transport (httpapi) -> service -> repository -> database
//	                         |-> domain (entities + ports)
//
// The composition root below is the only place that wires concrete
// implementations to the abstract ports, honouring the Dependency Inversion
// Principle and keeping every other layer independently testable.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/akshay/obe-backend/internal/config"
	"github.com/akshay/obe-backend/internal/domain"
	"github.com/akshay/obe-backend/internal/httpapi"
	"github.com/akshay/obe-backend/internal/httpapi/handler"
	"github.com/akshay/obe-backend/internal/pdf"
	"github.com/akshay/obe-backend/internal/platform/database"
	"github.com/akshay/obe-backend/internal/repository"
	"github.com/akshay/obe-backend/internal/security"
	"github.com/akshay/obe-backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	if cfg.IsRelease() {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.Open(cfg.DBDriver, cfg.DBDSN, cfg.IsRelease())
	if err != nil {
		log.Fatalf("database error: %v", err)
	}
	log.Printf("database connected (driver=%s)", cfg.DBDriver)

	// Repositories (adapters for the domain ports).
	userRepo := repository.NewUserRepository(db)
	paperRepo := repository.NewPaperRepository(db)
	questionRepo := repository.NewQuestionRepository(db)
	templateRepo := repository.NewTemplateRepository(db)

	// Security + PDF infrastructure.
	tokens := security.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)
	if cfg.ChromePath != "" {
		if st, err := os.Stat(cfg.ChromePath); err != nil {
			log.Printf("warning: CHROME_PATH=%q is not usable: %v", cfg.ChromePath, err)
		} else if st.IsDir() {
			log.Printf("warning: CHROME_PATH=%q points to a directory", cfg.ChromePath)
		} else {
			log.Printf("chromium configured at %s", cfg.ChromePath)
		}
	} else {
		log.Printf("CHROME_PATH is empty; chromedp will try to auto-detect a browser")
	}
	renderer := pdf.NewChromiumRenderer(cfg.ChromePath)
	encryptor := pdf.NewEncryptor()

	// Services (business logic).
	handlers := &handler.Handlers{
		Auth:      service.NewAuthService(userRepo, tokens),
		Generator: service.NewGeneratorService(paperRepo, templateRepo),
		Papers:    service.NewPaperService(paperRepo, questionRepo),
		Export:    service.NewExportService(paperRepo, renderer, encryptor, cfg.PDFOwnerPassword),
		Templates: service.NewTemplateService(templateRepo),
	}

	seed(context.Background(), cfg, userRepo, templateRepo)

	router := httpapi.NewRouter(cfg, tokens, handlers)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("server running on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Println("server stopped")
}

// seed bootstraps demo accounts and a sample template. Passwords come from the
// environment; in development safe defaults are used (never in release).
func seed(ctx context.Context, cfg config.Config, users domain.UserRepository, templates domain.TemplateRepository) {
	seedUser := func(name, email, password, role string) {
		if password == "" {
			log.Printf("skipping seed user %s; password env var not set", email)
			return
		}
		if u, err := users.FindByEmail(ctx, email); err == nil && u != nil {
			return
		}
		hash, err := security.HashPassword(password)
		if err != nil {
			log.Printf("seed %s failed: %v", email, err)
			return
		}
		if err := users.Create(ctx, &domain.User{Name: name, Email: email, PasswordHash: hash, Role: role}); err != nil {
			log.Printf("seed %s failed: %v", email, err)
			return
		}
		log.Printf("seeded %s account: %s", role, email)
	}

	seedUser("System Admin", "admin@demo.com", cfg.SeedAdminPassword, domain.RoleAdmin)
	seedUser("Test Teacher", "teacher@test.com", cfg.SeedTestPassword, domain.RoleTeacher)

	tmpl := &domain.Template{
		Name:          "Standard Class 10 Midterm",
		Description:   "Midterm pattern: Section A (10x1), Section B (5x2)",
		TotalMarks:    20,
		AllottedTime:  60,
		StructureJSON: `{"sections":[{"name":"Section A","type":"MCQ","count":10,"marks_per_question":1},{"name":"Section B","type":"Short Answer","count":5,"marks_per_question":2}]}`,
	}
	if err := templates.FirstOrCreateByName(ctx, tmpl); err == nil {
		log.Printf("sample template ready: %s", tmpl.Name)
	}
}
