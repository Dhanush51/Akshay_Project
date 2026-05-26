package controllers

import (
	"net/http"

	"github.com/akshay/obe-backend/config"
	"github.com/akshay/obe-backend/models"
	"github.com/gin-gonic/gin"
)

func currentUser(c *gin.Context) (uint, string, bool) {
	rawID, hasID := c.Get("user_id")
	rawRole, hasRole := c.Get("role")
	userID, idOK := rawID.(uint)
	role, roleOK := rawRole.(string)
	return userID, role, hasID && hasRole && idOK && roleOK && userID > 0
}

func loadAccessiblePaper(c *gin.Context, paperID any, preloadQuestions bool, preloadTemplate bool) (models.QuestionPaper, bool) {
	var paper models.QuestionPaper
	userID, role, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication is required"})
		return paper, false
	}

	query := config.DB.Model(&models.QuestionPaper{})
	if preloadQuestions {
		query = query.Preload("Questions")
	}
	if preloadTemplate {
		query = query.Preload("Template")
	}
	if role != "admin" {
		query = query.Where("user_id = ?", userID)
	}
	if err := query.First(&paper, paperID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Paper not found"})
		return paper, false
	}

	return paper, true
}
