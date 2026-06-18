package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/akshay/obe-backend/internal/domain"
	"github.com/akshay/obe-backend/internal/questionbank"
)

// MaxQuestionCount caps a single generation request.
const MaxQuestionCount = 50

const generatedTemplateName = "Generated Paper"

// GenerateInput is the transport-agnostic generation request.
type GenerateInput struct {
	PaperID         uint
	ExamName        string
	ClassLevel      string
	Subject         string
	Thresholds      string
	SyllabusText    string
	BloomLevels     string
	Difficulty      string
	Type            string
	Language        string
	InstitutionName string
	Count           int
	FileData        []byte // optional uploaded xlsx bytes
}

// GeneratorService builds papers from an uploaded question bank or syllabus
// text using the deterministic engine (no AI).
type GeneratorService struct {
	papers    domain.PaperRepository
	templates domain.TemplateRepository
}

// NewGeneratorService builds a GeneratorService.
func NewGeneratorService(papers domain.PaperRepository, templates domain.TemplateRepository) *GeneratorService {
	return &GeneratorService{papers: papers, templates: templates}
}

// Generate produces and persists questions for a paper.
func (s *GeneratorService) Generate(ctx context.Context, user domain.User, in GenerateInput) (*domain.QuestionPaper, error) {
	in.Subject = strings.TrimSpace(in.Subject)
	in.ClassLevel = strings.TrimSpace(in.ClassLevel)
	in.ExamName = strings.TrimSpace(in.ExamName)
	if in.Subject == "" {
		return nil, fmt.Errorf("%w: subject is required", domain.ErrValidation)
	}
	if in.Count <= 0 {
		in.Count = 10
	}
	if in.Count > MaxQuestionCount {
		return nil, fmt.Errorf("%w: count cannot exceed %d", domain.ErrValidation, MaxQuestionCount)
	}
	in.Language = normaliseLanguage(in.Language)

	crit := questionbank.Criteria{
		Subject:     in.Subject,
		ClassLevel:  in.ClassLevel,
		Count:       in.Count,
		Difficulty:  in.Difficulty,
		Type:        in.Type,
		BloomLevels: in.BloomLevels,
		Thresholds:  in.Thresholds,
	}

	var questions []domain.Question
	switch {
	case len(in.FileData) > 0:
		rows, err := questionbank.Parse(in.FileData)
		if err != nil {
			return nil, fmt.Errorf("%w: could not read the Excel question bank", domain.ErrValidation)
		}
		questions = questionbank.Select(rows, crit)
	case strings.TrimSpace(in.SyllabusText) != "":
		questions = questionbank.FromSyllabusText(in.SyllabusText, crit)
	default:
		return nil, fmt.Errorf("%w: provide syllabus text or upload an Excel question bank", domain.ErrValidation)
	}

	if len(questions) == 0 {
		return nil, domain.ErrNoQuestions
	}

	paper, err := s.ensurePaper(ctx, user, in)
	if err != nil {
		return nil, err
	}
	saved, err := s.papers.ReplaceQuestions(ctx, paper.ID, questions)
	if err != nil {
		return nil, err
	}
	paper.Questions = saved
	return paper, nil
}

func (s *GeneratorService) ensurePaper(ctx context.Context, user domain.User, in GenerateInput) (*domain.QuestionPaper, error) {
	if in.PaperID > 0 {
		paper, err := s.papers.Get(ctx, in.PaperID, ownerFilter(user, false, false))
		if err != nil {
			return nil, err
		}
		paper.Language = in.Language
		if in.InstitutionName != "" {
			paper.InstitutionName = in.InstitutionName
		}
		if err := s.papers.Update(ctx, paper); err != nil {
			return nil, err
		}
		return paper, nil
	}

	tmpl := &domain.Template{
		Name:          generatedTemplateName,
		Description:   "Deterministically generated question paper",
		AllottedTime:  60,
		StructureJSON: "{}",
	}
	if err := s.templates.FirstOrCreateByName(ctx, tmpl); err != nil {
		return nil, err
	}

	settings, _ := json.Marshal(map[string]any{
		"subject": in.Subject, "class_level": in.ClassLevel, "thresholds": in.Thresholds,
		"bloom_levels": in.BloomLevels, "difficulty": in.Difficulty, "language": in.Language,
		"type": in.Type, "count": in.Count,
	})

	name := in.ExamName
	if name == "" {
		name = in.Subject + " Question Paper"
	}
	paper := &domain.QuestionPaper{
		UserID:          user.ID,
		TemplateID:      tmpl.ID,
		Name:            name,
		InstitutionName: in.InstitutionName,
		Program:         in.ClassLevel,
		CourseName:      in.Subject,
		Language:        in.Language,
		Status:          "draft",
		SettingsJSON:    string(settings),
	}
	if err := s.papers.Create(ctx, paper); err != nil {
		return nil, err
	}
	return paper, nil
}

func normaliseLanguage(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case domain.LangKannada, "kn":
		return domain.LangKannada
	case domain.LangHindi, "hi":
		return domain.LangHindi
	default:
		return domain.LangEnglish
	}
}
