package controllers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/akshay/obe-backend/config"
	"github.com/akshay/obe-backend/models"
	"github.com/akshay/obe-backend/utils"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

// In an enterprise app, we'd use S3. For fast local dev, we upload to /uploads
const UploadDir = "./uploads"
const MaxQuestionCount = 50

func init() {
	os.MkdirAll(UploadDir, os.ModePerm)
}

func UploadSyllabusFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file is received"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".xlsx" && ext != ".xls" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only Excel question bank files (.xlsx, .xls) are supported"})
		return
	}
	if file.Size > 10<<20 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File size must be 10 MB or smaller"})
		return
	}

	dst, err := buildUploadPath(file.Filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file name"})
		return
	}
	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message":   "File uploaded successfully",
		"file_path": dst,
	})
}

type GenerateRequest struct {
	PaperID      uint   `json:"paper_id"`
	ExamName     string `json:"exam_name"`
	ClassLevel   string `json:"class_level"`
	Subject      string `json:"subject"`
	Thresholds   string `json:"thresholds"`
	SyllabusText string `json:"syllabus_text"`
	FilePath     string `json:"file_path"`
	BloomLevels  string `json:"bloom_levels"`
	Difficulty   string `json:"difficulty"`
	Language     string `json:"language"`
	Type         string `json:"type"`
	Count        int    `json:"count"`
}

func GenerateQuestions(c *gin.Context) {
	var req GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _, ok := currentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication is required"})
		return
	}

	req.Subject = strings.TrimSpace(req.Subject)
	if req.Subject == "" {
		req.Subject = extractField(req.SyllabusText, "Subject")
	}
	req.ClassLevel = strings.TrimSpace(req.ClassLevel)
	req.ExamName = strings.TrimSpace(req.ExamName)
	req.Thresholds = strings.TrimSpace(req.Thresholds)
	if req.Subject == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Subject is required"})
		return
	}
	if req.Count <= 0 {
		req.Count = 10
	}
	if req.Count > MaxQuestionCount {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Count cannot exceed %d", MaxQuestionCount)})
		return
	}
	if strings.TrimSpace(req.Language) == "" {
		req.Language = "English"
	}
	if strings.TrimSpace(req.Difficulty) == "" {
		req.Difficulty = "Medium"
	}
	if strings.TrimSpace(req.Type) == "" {
		req.Type = "Mixed"
	}

	textToProcess := strings.TrimSpace(req.SyllabusText)
	var imageMap map[int]string
	if req.FilePath != "" {
		uploadPath, err := resolveUploadPath(req.FilePath)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		fmt.Println("Extracting text from " + uploadPath)
		ext := strings.ToLower(filepath.Ext(uploadPath))
		if ext == ".xlsx" || ext == ".xls" {
			f, err := excelize.OpenFile(uploadPath)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read excel file: " + err.Error()})
				return
			}
			defer f.Close()

			// Extract Images from Excel Rows
			imageMap = make(map[int]string)

			var builder strings.Builder
			for _, sheet := range f.GetSheetMap() {
				rows, _ := f.GetRows(sheet)
				for rIdx, row := range rows {
					builder.WriteString(fmt.Sprintf("ROW_INDEX %d: ", rIdx+1))
					for cIdx, colCell := range row {
						cellName, _ := excelize.CoordinatesToCellName(cIdx+1, rIdx+1)
						pics, err := f.GetPictures(sheet, cellName)
						if err == nil && len(pics) > 0 {
							base64Str := base64.StdEncoding.EncodeToString(pics[0].File)
							imageMap[rIdx+1] = base64Str
							builder.WriteString("[HAS_EMBEDDED_IMAGE] ")
						}
						builder.WriteString(colCell + " | ")
					}
					builder.WriteString("\n")
				}
			}
			textToProcess = strings.TrimSpace(req.SyllabusText) + "\n\nExtract syllabus questions directly from this dataset:\n" + builder.String()
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Only Excel question bank files are supported"})
			return
		}
	}

	if textToProcess == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Syllabus text or file path is required"})
		return
	}

	questionsInput, err := utils.GenerateQuestionsFromText(
		textToProcess,
		req.Subject,
		req.ClassLevel,
		req.Thresholds,
		req.BloomLevels,
		req.Difficulty,
		req.Type,
		req.Count,
		req.Language,
	)

	if err != nil {
		fmt.Println("------------- GEMINI API EXCEPTION -------------")
		fmt.Println(err.Error())
		fmt.Println("------------------------------------------------")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "AI Generation Failed: " + err.Error()})
		return
	}
	if len(questionsInput) == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "No subject-matching questions were produced. Add more syllabus detail or upload a matching question bank."})
		return
	}

	if len(questionsInput) > req.Count {
		questionsInput = questionsInput[:req.Count]
	}

	paper, err := ensureGenerationPaper(c, userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to prepare paper: " + err.Error()})
		return
	}

	var savedQuestions []models.Question
	err = config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("paper_id = ?", paper.ID).Delete(&models.Question{}).Error; err != nil {
			return err
		}
		for _, qi := range questionsInput {
			q := models.Question{
				PaperID:         paper.ID,
				ContentRichText: strings.TrimSpace(qi.ContentRichText),
				AnswerRichText:  strings.TrimSpace(qi.AnswerRichText),
				Type:            strings.TrimSpace(qi.Type),
				BloomLevel:      strings.TrimSpace(qi.BloomLevel),
				Difficulty:      strings.TrimSpace(qi.Difficulty),
				OBEMapping:      strings.TrimSpace(qi.OBEMapping),
				Marks:           qi.Marks,
			}
			if q.Marks <= 0 {
				q.Marks = 1
			}
			if imageMap != nil && qi.ExcelRowIndex > 0 {
				q.ImageBase64 = imageMap[qi.ExcelRowIndex]
			}
			if err := tx.Create(&q).Error; err != nil {
				return err
			}
			savedQuestions = append(savedQuestions, q)
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save generated questions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Questions generated and saved successfully",
		"paper":     paper,
		"questions": savedQuestions,
	})
}

func ensureGenerationPaper(c *gin.Context, userID uint, req GenerateRequest) (models.QuestionPaper, error) {
	if req.PaperID > 0 {
		paper, ok := loadAccessiblePaper(c, req.PaperID, false, false)
		if !ok {
			return paper, errors.New("paper is not accessible")
		}
		return paper, nil
	}

	var template models.Template
	if err := config.DB.Where("name = ?", "AI Generated Paper").FirstOrCreate(&template, models.Template{
		Name:          "AI Generated Paper",
		Description:   "Dynamic template for AI-generated question papers",
		AllottedTime:  60,
		TotalMarks:    0,
		StructureJSON: "{}",
	}).Error; err != nil {
		return models.QuestionPaper{}, err
	}

	settings, _ := json.Marshal(gin.H{
		"subject":      req.Subject,
		"class_level":  req.ClassLevel,
		"thresholds":   req.Thresholds,
		"bloom_levels": req.BloomLevels,
		"difficulty":   req.Difficulty,
		"language":     req.Language,
		"type":         req.Type,
		"count":        req.Count,
	})

	name := req.ExamName
	if name == "" {
		name = req.Subject + " Question Paper"
	}
	paper := models.QuestionPaper{
		UserID:       userID,
		TemplateID:   template.ID,
		Name:         name,
		Program:      req.ClassLevel,
		CourseName:   req.Subject,
		Status:       "draft",
		SettingsJSON: string(settings),
	}
	return paper, config.DB.Create(&paper).Error
}

func buildUploadPath(originalName string) (string, error) {
	ext := strings.ToLower(filepath.Ext(originalName))
	base := strings.TrimSuffix(filepath.Base(originalName), ext)
	re := regexp.MustCompile(`[^a-zA-Z0-9_-]+`)
	base = re.ReplaceAllString(base, "_")
	base = strings.Trim(base, "_")
	if base == "" {
		base = "question_bank"
	}
	randomBytes := make([]byte, 8)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	return filepath.Join(UploadDir, base+"_"+hex.EncodeToString(randomBytes)+ext), nil
}

func resolveUploadPath(input string) (string, error) {
	absUploadDir, err := filepath.Abs(UploadDir)
	if err != nil {
		return "", err
	}
	absInput, err := filepath.Abs(input)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absUploadDir, absInput)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", errors.New("Invalid upload path")
	}
	if _, err := os.Stat(absInput); err != nil {
		return "", errors.New("Uploaded file was not found")
	}
	return absInput, nil
}

func extractField(text string, field string) string {
	re := regexp.MustCompile(`(?im)^` + regexp.QuoteMeta(field) + `\s*:\s*(.+)$`)
	match := re.FindStringSubmatch(text)
	if len(match) < 2 {
		return ""
	}
	return strings.TrimSpace(match[1])
}
