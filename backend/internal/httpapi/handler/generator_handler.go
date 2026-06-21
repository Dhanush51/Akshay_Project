package handler

import (
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/akshay/obe-backend/internal/service"
	"github.com/gin-gonic/gin"
)

// generateJSON mirrors the JSON body used when no file is uploaded.
type generateJSON struct {
	PaperID         uint   `json:"paper_id"`
	ExamName        string `json:"exam_name"`
	ClassLevel      string `json:"class_level"`
	Subject         string `json:"subject"`
	Thresholds      string `json:"thresholds"`
	SyllabusText    string `json:"syllabus_text"`
	BloomLevels     string `json:"bloom_levels"`
	Difficulty      string `json:"difficulty"`
	Type            string `json:"type"`
	Language        string `json:"language"`
	InstitutionName string `json:"institution_name"`
	Count           int    `json:"count"`
}

// Generate builds a paper from an uploaded Excel bank or syllabus text.
// It accepts either multipart/form-data (with an optional "file") or JSON, so
// upload + generation happen in a single, stateless request (no server disk).
func (h *Handlers) Generate(c *gin.Context) {
	user, ok := mustUser(c)
	if !ok {
		return
	}

	var in service.GenerateInput
	contentType := c.GetHeader("Content-Type")

	if strings.HasPrefix(contentType, "multipart/form-data") {
		in = service.GenerateInput{
			PaperID:         uintForm(c, "paper_id"),
			ExamName:        c.PostForm("exam_name"),
			ClassLevel:      c.PostForm("class_level"),
			Subject:         c.PostForm("subject"),
			Thresholds:      c.PostForm("thresholds"),
			SyllabusText:    c.PostForm("syllabus_text"),
			BloomLevels:     c.PostForm("bloom_levels"),
			Difficulty:      c.PostForm("difficulty"),
			Type:            c.PostForm("type"),
			Language:        c.PostForm("language"),
			InstitutionName: c.PostForm("institution_name"),
			Count:           intForm(c, "count"),
		}
		if fh, err := c.FormFile("file"); err == nil && fh != nil {
			ext := strings.ToLower(filepath.Ext(fh.Filename))
			if ext != ".xlsx" && ext != ".xls" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Only Excel question banks (.xlsx, .xls) are supported"})
				return
			}
			f, err := fh.Open()
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Could not read the uploaded file"})
				return
			}
			defer f.Close()
			data, err := io.ReadAll(f)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Could not read the uploaded file"})
				return
			}
			in.FileData = data
		}
	} else {
		var body generateJSON
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		in = service.GenerateInput{
			PaperID: body.PaperID, ExamName: body.ExamName, ClassLevel: body.ClassLevel,
			Subject: body.Subject, Thresholds: body.Thresholds, SyllabusText: body.SyllabusText,
			BloomLevels: body.BloomLevels, Difficulty: body.Difficulty, Type: body.Type,
			Language: body.Language, InstitutionName: body.InstitutionName, Count: body.Count,
		}
	}

	paper, err := h.Generator.Generate(c.Request.Context(), user, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":   "Questions generated and saved successfully",
		"paper":     paper,
		"questions": paper.Questions,
	})
}

func intForm(c *gin.Context, key string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(c.PostForm(key)))
	return v
}

func uintForm(c *gin.Context, key string) uint {
	v, _ := strconv.ParseUint(strings.TrimSpace(c.PostForm(key)), 10, 64)
	return uint(v)
}
