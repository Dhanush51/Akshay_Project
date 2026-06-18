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

	headers := []string{"Q.No", "Question Content", "Question Type", "Bloom Level", "Difficulty", "OBE Mapping", "Marks", "Answer / Explanation"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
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
