package controllers

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/akshay/obe-backend/config"
	"github.com/akshay/obe-backend/models"
	"github.com/akshay/obe-backend/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/generative-ai-go/genai"
)

type RefreshRequest struct {
	QuestionID  uint   `json:"question_id" binding:"required"`
	Target      string `json:"target"`      // "question" or "answer"
	Instruction string `json:"instruction"` // e.g., "make it more impactful", "more detailed"
}

func RefreshQuestionOrAnswer(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var question models.Question
	if err := config.DB.First(&question, req.QuestionID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Question not found"})
		return
	}
	if _, ok := loadAccessiblePaper(c, question.PaperID, false, false); !ok {
		return
	}

	if utils.GeminiClient == nil {
		utils.InitGemini()
	}

	prompt := ""
	if req.Target == "question" {
		prompt = fmt.Sprintf("Rephrase this exam question to be more impactful and clearer. Follow this instruction if provided: '%s'. Just output the new question text without styling/prefix. Original Question: %s", req.Instruction, question.ContentRichText)
	} else if req.Target == "answer" {
		prompt = fmt.Sprintf("Generate a more comprehensive and detailed explanation for this answer. Follow this instruction if provided: '%s'. Just output the new answer without styling/prefix. Question: %s. Original Answer: %s", req.Instruction, question.ContentRichText, question.AnswerRichText)
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Target must be 'question' or 'answer'"})
		return
	}

	ctx := context.Background()
	model := utils.GeminiClient.GenerativeModel(utils.GeminiModelName())
	model.SetTemperature(0.7)

	resp, err := model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI failed: " + err.Error()})
		return
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Empty response from Gemini"})
		return
	}

	newText := ""
	for _, part := range resp.Candidates[0].Content.Parts {
		if textPart, ok := part.(genai.Text); ok {
			newText += string(textPart)
		}
	}

	if req.Target == "question" {
		question.ContentRichText = newText
	} else {
		question.AnswerRichText = newText
	}

	config.DB.Save(&question)

	c.JSON(http.StatusOK, gin.H{
		"message":  "Refreshed successfully",
		"question": question,
	})
}

func GetQuestionsByPaper(c *gin.Context) {
	paperID := c.Param("paper_id")
	paper, ok := loadAccessiblePaper(c, paperID, true, false)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, paper.Questions)
}

func DeleteQuestion(c *gin.Context) {
	id := c.Param("id")
	var question models.Question
	if err := config.DB.First(&question, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Question not found"})
		return
	}
	if _, ok := loadAccessiblePaper(c, question.PaperID, false, false); !ok {
		return
	}
	if err := config.DB.Delete(&question).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete question"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}

func UpdateQuestion(c *gin.Context) {
	id := c.Param("id")
	var question models.Question
	if err := config.DB.First(&question, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}
	if _, ok := loadAccessiblePaper(c, question.PaperID, false, false); !ok {
		return
	}

	var input struct {
		ContentRichText string `json:"content_rich_text"`
		AnswerRichText  string `json:"answer_rich_text"`
		Type            string `json:"type"`
		BloomLevel      string `json:"bloom_level"`
		Difficulty      string `json:"difficulty"`
		OBEMapping      string `json:"obe_mapping"`
		Marks           int    `json:"marks"`
		Part            string `json:"part"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if strings.TrimSpace(input.ContentRichText) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Question text is required"})
		return
	}
	if input.Marks < 0 || input.Marks > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Marks must be between 0 and 100"})
		return
	}

	question.ContentRichText = strings.TrimSpace(input.ContentRichText)
	question.AnswerRichText = strings.TrimSpace(input.AnswerRichText)
	question.Type = strings.TrimSpace(input.Type)
	question.BloomLevel = strings.TrimSpace(input.BloomLevel)
	question.Difficulty = strings.TrimSpace(input.Difficulty)
	question.OBEMapping = strings.TrimSpace(input.OBEMapping)
	question.Marks = input.Marks
	question.Part = strings.TrimSpace(input.Part)

	config.DB.Save(&question)
	c.JSON(http.StatusOK, question)
}
