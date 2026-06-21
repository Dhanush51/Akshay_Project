// Package handler contains thin Gin handlers. They parse requests, delegate to
// services, and map domain errors to HTTP responses — no business logic here.
package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/akshay/obe-backend/internal/domain"
	"github.com/akshay/obe-backend/internal/httpapi/middleware"
	"github.com/akshay/obe-backend/internal/service"
	"github.com/gin-gonic/gin"
)

// Handlers bundles the service dependencies for all routes.
type Handlers struct {
	Auth      *service.AuthService
	Generator *service.GeneratorService
	Papers    *service.PaperService
	Export    *service.ExportService
	Templates *service.TemplateService
}

// fail maps a domain error to the right HTTP status and a safe message.
func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrValidation):
		c.JSON(http.StatusBadRequest, gin.H{"error": userMessage(err)})
	case errors.Is(err, domain.ErrUnauthorized):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
	case errors.Is(err, domain.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient privileges"})
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Resource not found"})
	case errors.Is(err, domain.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "Email already registered"})
	case errors.Is(err, domain.ErrNoQuestions):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "No matching questions were produced. Add more syllabus detail or upload a matching question bank."})
	default:
		log.Printf("internal handler error method=%s path=%s error=%v", c.Request.Method, c.FullPath(), err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong. Please try again."})
	}
}

// userMessage strips the sentinel wrapper, leaving the human-readable part.
func userMessage(err error) string {
	msg := err.Error()
	if i := indexOf(msg, ": "); i >= 0 {
		return msg[i+2:]
	}
	return msg
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// mustUser extracts the authenticated user or aborts.
func mustUser(c *gin.Context) (domain.User, bool) {
	u, ok := middleware.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication is required"})
		return domain.User{}, false
	}
	return u, true
}
