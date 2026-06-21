package handler

import (
	"net/http"
	"strconv"

	"github.com/akshay/obe-backend/internal/service"
	"github.com/gin-gonic/gin"
)

func paramUint(c *gin.Context, key string) (uint, bool) {
	v, err := strconv.ParseUint(c.Param(key), 10, 64)
	if err != nil || v == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid identifier"})
		return 0, false
	}
	return uint(v), true
}

// ListPapers returns the caller's papers (all papers for admins).
func (h *Handlers) ListPapers(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}
	papers, err := h.Papers.List(c.Request.Context(), user)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, papers)
}

// GetPaper returns a single accessible paper.
func (h *Handlers) GetPaper(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}
	id, ok := paramUint(c, "paper_id")
	if !ok {
		return
	}
	paper, err := h.Papers.Get(c.Request.Context(), id, user)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, paper)
}

// GetQuestions returns the questions of an accessible paper.
func (h *Handlers) GetQuestions(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}
	id, ok := paramUint(c, "paper_id")
	if !ok {
		return
	}
	qs, err := h.Papers.Questions(c.Request.Context(), id, user)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, qs)
}

type updatePaperRequest struct {
	Name            *string `json:"name"`
	InstitutionName *string `json:"institution_name"`
	Language        *string `json:"language"`
	Program         *string `json:"program"`
	CourseName      *string `json:"course_name"`
	PDFPassword     *string `json:"pdf_password"`
}

// UpdatePaper edits paper metadata (including the PDF password).
func (h *Handlers) UpdatePaper(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}
	id, ok := paramUint(c, "paper_id")
	if !ok {
		return
	}
	var req updatePaperRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	paper, err := h.Papers.UpdatePaper(c.Request.Context(), id, user, service.UpdatePaperInput{
		Name: req.Name, InstitutionName: req.InstitutionName, Language: req.Language,
		Program: req.Program, CourseName: req.CourseName, PDFPassword: req.PDFPassword,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, paper)
}

type updateQuestionRequest struct {
	ContentRichText string `json:"content_rich_text"`
	AnswerRichText  string `json:"answer_rich_text"`
	Type            string `json:"type"`
	BloomLevel      string `json:"bloom_level"`
	Difficulty      string `json:"difficulty"`
	OBEMapping      string `json:"obe_mapping"`
	Marks           int    `json:"marks"`
}

// UpdateQuestion edits a single question.
func (h *Handlers) UpdateQuestion(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}
	id, ok := paramUint(c, "id")
	if !ok {
		return
	}
	var req updateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	q, err := h.Papers.UpdateQuestion(c.Request.Context(), id, user, service.QuestionInput{
		ContentRichText: req.ContentRichText, AnswerRichText: req.AnswerRichText, Type: req.Type,
		BloomLevel: req.BloomLevel, Difficulty: req.Difficulty, OBEMapping: req.OBEMapping, Marks: req.Marks,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, q)
}

// DeleteQuestion removes a single question.
func (h *Handlers) DeleteQuestion(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}
	id, ok := paramUint(c, "id")
	if !ok {
		return
	}
	if err := h.Papers.DeleteQuestion(c.Request.Context(), id, user); err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}
