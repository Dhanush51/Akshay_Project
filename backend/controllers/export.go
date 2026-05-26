package controllers

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"github.com/akshay/obe-backend/models"
	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
	"github.com/xuri/excelize/v2"
)

func ExportExcel(c *gin.Context) {
	paperID := c.Param("paper_id")
	paper, ok := loadAccessiblePaper(c, paperID, true, false)
	if !ok {
		return
	}

	f := excelize.NewFile()
	sheetName := "Question Bank"
	f.SetSheetName("Sheet1", sheetName)

	headers := []string{"Q.No", "Question Content", "Question Type", "Bloom Level", "Difficulty", "OBE Mapping", "Marks", "Answer / Explanation"}
	for i, h := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, h)
	}

	for i, q := range paper.Questions {
		row := i + 2
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), q.ContentRichText)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), q.Type)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), q.BloomLevel)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), q.Difficulty)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), q.OBEMapping)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), q.Marks)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), q.AnswerRichText)
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"question_bank_%d.xlsx\"", paper.ID))
	f.Write(c.Writer)
}

func ExportPDF(c *gin.Context) {
	paperID := c.Param("paper_id")
	mode := c.Query("mode")

	paper, ok := loadAccessiblePaper(c, paperID, true, true)
	if !ok {
		return
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	if paper.Password != "" {
		pdf.SetProtection(gofpdf.CnProtectPrint, paper.Password, paper.Password)
	}

	pdf.AddPage()

	if mode == "answer_key" {
		pdf.SetFont("Arial", "B", 16)
		pdf.SetTextColor(0, 0, 0)
		pdf.CellFormat(0, 10, paper.InstitutionName+" - ANSWER KEY", "", 1, "C", false, 0, "")
		pdf.Ln(10)
		for i, q := range paper.Questions {
			pdf.SetFont("Arial", "B", 11)
			pdf.MultiCell(0, 8, fmt.Sprintf("Q%d. Answer:", i+1), "", "L", false)
			pdf.SetFont("Arial", "", 11)
			pdf.MultiCell(0, 6, q.AnswerRichText, "", "L", false)
			pdf.Ln(4)
		}
		var buf bytes.Buffer
		pdf.Output(&buf)
		c.Header("Content-Type", "application/pdf")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"answer_key_%d.pdf\"", paper.ID))
		c.Data(http.StatusOK, "application/pdf", buf.Bytes())
		return
	}

	// Calculate top matter
	totalMarks := 0
	for _, q := range paper.Questions {
		totalMarks += q.Marks
	}

	// Add Top Matter
	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(0, 10, "SUMMATIVE ASSESSMENT", "", 1, "C", false, 0, "")
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(0, 8, paper.InstitutionName, "", 1, "C", false, 0, "")
	pdf.Ln(4)
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(95, 6, "SUBJECT: "+strings.ToUpper(paper.CourseName), "", 0, "L", false, 0, "")
	pdf.CellFormat(95, 6, fmt.Sprintf("MARKS: %d", totalMarks), "", 1, "R", false, 0, "")
	pdf.CellFormat(95, 6, "GRADE: "+paper.Program, "", 0, "L", false, 0, "")
	durationStr := "___"
	if paper.Template.AllottedTime > 0 {
		durationStr = fmt.Sprintf("%d HRS", paper.Template.AllottedTime/60)
	}
	pdf.CellFormat(95, 6, "TIME: "+durationStr, "", 1, "R", false, 0, "")
	pdf.CellFormat(0, 6, "NAME: _______________________", "", 1, "C", false, 0, "")
	pdf.SetLineWidth(0.5)
	pdf.Line(10, pdf.GetY()+2, 200, pdf.GetY()+2)
	pdf.Ln(6)

	// Group and sort
	// Priority: 1=MCQ, 2=Fill in blanks, 3=Short, 4=Long, 5=Others
	type SectionData struct {
		Name       string
		Questions  []models.Question
		TotalMarks int
		Count      int
		Priority   int
	}
	groups := make(map[string]*SectionData)
	for _, q := range paper.Questions {
		key := strings.ToLower(q.Type)
		if _, ok := groups[key]; !ok {
			prio := 5
			if strings.Contains(key, "mcq") {
				prio = 1
			} else if strings.Contains(key, "fill") || strings.Contains(key, "blank") {
				prio = 2
			} else if q.Marks <= 2 {
				prio = 3
			} else {
				prio = 4
			}
			groups[key] = &SectionData{Name: q.Type, Priority: prio}
		}
		groups[key].Questions = append(groups[key].Questions, q)
		groups[key].TotalMarks += q.Marks
		groups[key].Count++
	}

	// Convert map to slice and sort brutally
	var sorted []SectionData
	for _, v := range groups {
		sorted = append(sorted, *v)
	}
	// Simple bubble sort for custom logic
	for i := 0; i < len(sorted)-1; i++ {
		for j := 0; j < len(sorted)-i-1; j++ {
			if sorted[j].Priority > sorted[j+1].Priority {
				sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
			} else if sorted[j].Priority == sorted[j+1].Priority {
				if len(sorted[j].Questions) > 0 && len(sorted[j+1].Questions) > 0 && sorted[j].Questions[0].Marks > sorted[j+1].Questions[0].Marks {
					sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
				}
			}
		}
	}

	roman := []string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X"}

	qCounter := 1
	bloomCounts := make(map[string]int)

	for sIdx, sec := range sorted {
		rNum := roman[sIdx%len(roman)]
		pdf.SetFont("Arial", "B", 12)
		pdf.SetTextColor(0, 0, 0)

		// Title Left, Marks Right
		yBefore := pdf.GetY()
		heading := fmt.Sprintf("%s.  %s", rNum, sec.Name)
		pdf.Text(10, yBefore+5, heading)

		if sec.Count > 0 {
			markTxt := fmt.Sprintf("%dx%d=%d", sec.Count, sec.Questions[0].Marks, sec.TotalMarks)
			pdf.SetXY(160, yBefore)
			pdf.CellFormat(40, 8, markTxt, "", 1, "R", false, 0, "")
		} else {
			pdf.Ln(8)
		}

		for _, q := range sec.Questions {
			bloomCounts[q.BloomLevel]++

			pdf.SetFont("Arial", "", 11)
			pdf.SetTextColor(0, 0, 0)

			// Format: " 1) Question text"
			qPrefix := fmt.Sprintf("    %d) ", qCounter)
			pdf.SetX(15)
			pdf.MultiCell(180, 6, qPrefix+strings.ReplaceAll(q.ContentRichText, "\n", " "), "", "L", false)

			// Embedded Image logic (only handles standard Base64 if perfectly extracted)
			if q.ImageBase64 != "" {
				imgData, decErr := base64.StdEncoding.DecodeString(q.ImageBase64)
				if decErr == nil {
					imgReader := bytes.NewReader(imgData)
					imgName := fmt.Sprintf("img_%d", q.ID)
					opt := gofpdf.ImageOptions{ImageType: "PNG"}
					pdf.RegisterImageOptionsReader(imgName, opt, imgReader)
					pdf.Ln(2)
					pdf.SetX(25)
					pdf.Image(imgName, pdf.GetX(), pdf.GetY(), 60, 0, false, "", 0, "")
					pdf.Ln(45)
				}
			}
			qCounter++
			pdf.Ln(2)
		}
		pdf.Ln(4)
	}

	// Bottom Bloom's Taxonomy Summary
	pdf.Ln(10)
	pdf.SetLineWidth(0.2)
	pdf.Line(10, pdf.GetY(), 200, pdf.GetY())
	pdf.Ln(4)
	pdf.SetFont("Arial", "I", 9)
	pdf.SetTextColor(100, 100, 100)
	bloomStr := "Bloom's Taxonomy Coverage: "
	for bLevel, c := range bloomCounts {
		if bLevel == "" {
			bLevel = "Unmapped"
		}
		bloomStr += fmt.Sprintf("[%s: %d] ", bLevel, c)
	}
	pdf.MultiCell(0, 5, bloomStr, "", "C", false)

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate PDF"})
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"question_paper_%d.pdf\"", paper.ID))
	c.Data(http.StatusOK, "application/pdf", buf.Bytes())
}
