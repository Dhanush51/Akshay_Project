package service

import (
	"bytes"
	"context"
	"fmt"

	"github.com/akshay/obe-backend/internal/domain"
	"github.com/xuri/excelize/v2"
)

// ExportService renders and protects exported papers.
type ExportService struct {
	papers        domain.PaperRepository
	renderer      domain.PDFRenderer
	encryptor     domain.PDFEncryptor
	ownerPassword string // principal/admin master owner password (from config)
}

// NewExportService builds an ExportService.
func NewExportService(papers domain.PaperRepository, renderer domain.PDFRenderer, encryptor domain.PDFEncryptor, ownerPassword string) *ExportService {
	return &ExportService{papers: papers, renderer: renderer, encryptor: encryptor, ownerPassword: ownerPassword}
}

// Export holds rendered output ready to stream.
type Export struct {
	Data        []byte
	Filename    string
	ContentType string
}

// ExportPDF renders a paper (or its answer key) and applies role passwords.
func (s *ExportService) ExportPDF(ctx context.Context, id uint, user domain.User, answerKey bool) (*Export, error) {
	paper, err := s.papers.Get(ctx, id, ownerFilter(user, true, true))
	if err != nil {
		return nil, err
	}

	doc := buildDocument(paper, answerKey)
	raw, err := s.renderer.Render(ctx, doc)
	if err != nil {
		return nil, err
	}

	// userPassword = teacher's per-paper password; ownerPassword = principal master.
	protected, err := s.encryptor.Protect(raw, paper.PDFPassword, s.ownerPassword)
	if err != nil {
		return nil, err
	}

	prefix := "question_paper"
	if answerKey {
		prefix = "answer_key"
	}
	return &Export{
		Data:        protected,
		Filename:    fmt.Sprintf("%s_%d.pdf", prefix, paper.ID),
		ContentType: "application/pdf",
	}, nil
}

// ExportExcel writes the paper's question bank to an xlsx file.
func (s *ExportService) ExportExcel(ctx context.Context, id uint, user domain.User) (*Export, error) {
	paper, err := s.papers.Get(ctx, id, ownerFilter(user, true, false))
	if err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	defer f.Close()
	sheet := "Question Bank"
	f.SetSheetName("Sheet1", sheet)
	f.SetDocProps(&excelize.DocProperties{
		Title:    paper.Name + " Question Bank",
		Subject:  paper.CourseName,
		Category: "Question Bank",
	})

	headers := []string{"Q.No", "Question Content", "Question Type", "Bloom Level", "Difficulty", "OBE Mapping", "Marks", "Answer / Explanation"}
	headerStyle, bodyStyle, numberStyle := excelStyles(f)
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
	lastCol, _ := excelize.ColumnNumberToName(len(headers))
	_ = f.SetCellStyle(sheet, "A1", lastCol+"1", headerStyle)
	for i, q := range paper.Questions {
		row := i + 2
		set := func(col int, v any) {
			cell, _ := excelize.CoordinatesToCellName(col, row)
			f.SetCellValue(sheet, cell, v)
		}
		set(1, i+1)
		set(2, q.ContentRichText)
		set(3, q.Type)
		set(4, q.BloomLevel)
		set(5, q.Difficulty)
		set(6, q.OBEMapping)
		set(7, q.Marks)
		set(8, q.AnswerRichText)
	}
	organizeQuestionBankSheet(f, sheet, len(paper.Questions), len(headers), bodyStyle, numberStyle)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return &Export{
		Data:        buf.Bytes(),
		Filename:    fmt.Sprintf("question_bank_%d.xlsx", paper.ID),
		ContentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	}, nil
}

func excelStyles(f *excelize.File) (headerStyle, bodyStyle, numberStyle int) {
	headerStyle, _ = f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1F4E79"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    thinBorders("D9EAF7"),
	})
	bodyStyle, _ = f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
		Border:    thinBorders("D9EAF7"),
	})
	numberStyle, _ = f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "top", WrapText: true},
		Border:    thinBorders("D9EAF7"),
	})
	return headerStyle, bodyStyle, numberStyle
}

func organizeQuestionBankSheet(f *excelize.File, sheet string, questionCount, headerCount, bodyStyle, numberStyle int) {
	lastCol, _ := excelize.ColumnNumberToName(headerCount)
	lastRow := questionCount + 1
	if lastRow < 1 {
		lastRow = 1
	}
	lastCell := fmt.Sprintf("%s%d", lastCol, lastRow)

	_ = f.SetColWidth(sheet, "A", "A", 8)
	_ = f.SetColWidth(sheet, "B", "B", 58)
	_ = f.SetColWidth(sheet, "C", "C", 24)
	_ = f.SetColWidth(sheet, "D", "D", 20)
	_ = f.SetColWidth(sheet, "E", "E", 16)
	_ = f.SetColWidth(sheet, "F", "F", 14)
	_ = f.SetColWidth(sheet, "G", "G", 10)
	_ = f.SetColWidth(sheet, "H", "H", 58)
	_ = f.SetRowHeight(sheet, 1, 28)

	if questionCount > 0 {
		_ = f.SetCellStyle(sheet, "B2", lastCell, bodyStyle)
		_ = f.SetCellStyle(sheet, "A2", fmt.Sprintf("A%d", lastRow), numberStyle)
		_ = f.SetCellStyle(sheet, "G2", fmt.Sprintf("G%d", lastRow), numberStyle)
		for row := 2; row <= lastRow; row++ {
			_ = f.SetRowHeight(sheet, row, 42)
		}
	}

	_ = f.AutoFilter(sheet, "A1:"+lastCell, nil)
	_ = f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		Split:       false,
		XSplit:      0,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
	})
	_ = f.SetSheetView(sheet, 0, &excelize.ViewOptions{ShowGridLines: boolPtr(false)})
}

func thinBorders(color string) []excelize.Border {
	return []excelize.Border{
		{Type: "left", Color: color, Style: 1},
		{Type: "right", Color: color, Style: 1},
		{Type: "top", Color: color, Style: 1},
		{Type: "bottom", Color: color, Style: 1},
	}
}

func boolPtr(v bool) *bool {
	return &v
}
