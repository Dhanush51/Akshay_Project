package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/akshay/obe-backend/internal/domain"
)

// PaperService manages papers and their questions with role-based access.
type PaperService struct {
	papers    domain.PaperRepository
	questions domain.QuestionRepository
}

// NewPaperService builds a PaperService.
func NewPaperService(papers domain.PaperRepository, questions domain.QuestionRepository) *PaperService {
	return &PaperService{papers: papers, questions: questions}
}

// Get returns a single paper the caller may access.
func (s *PaperService) Get(ctx context.Context, id uint, user domain.User) (*domain.QuestionPaper, error) {
	return s.papers.Get(ctx, id, ownerFilter(user, true, true))
}

// List returns the papers the caller may access.
func (s *PaperService) List(ctx context.Context, user domain.User) ([]domain.QuestionPaper, error) {
	return s.papers.List(ctx, ownerFilter(user, false, false))
}

// Questions returns the questions of an accessible paper.
func (s *PaperService) Questions(ctx context.Context, paperID uint, user domain.User) ([]domain.Question, error) {
	p, err := s.papers.Get(ctx, paperID, ownerFilter(user, true, false))
	if err != nil {
		return nil, err
	}
	return p.Questions, nil
}

// UpdatePaperInput carries editable paper metadata.
type UpdatePaperInput struct {
	Name            *string
	InstitutionName *string
	Language        *string
	Program         *string
	CourseName      *string
	PDFPassword     *string // nil = unchanged; "" = clear
}

// UpdatePaper updates paper metadata, including the PDF password.
func (s *PaperService) UpdatePaper(ctx context.Context, id uint, user domain.User, in UpdatePaperInput) (*domain.QuestionPaper, error) {
	p, err := s.papers.Get(ctx, id, ownerFilter(user, false, false))
	if err != nil {
		return nil, err
	}
	if in.Name != nil {
		p.Name = strings.TrimSpace(*in.Name)
	}
	if in.InstitutionName != nil {
		p.InstitutionName = strings.TrimSpace(*in.InstitutionName)
	}
	if in.Program != nil {
		p.Program = strings.TrimSpace(*in.Program)
	}
	if in.CourseName != nil {
		p.CourseName = strings.TrimSpace(*in.CourseName)
	}
	if in.Language != nil {
		p.Language = normaliseLanguage(*in.Language)
	}
	if in.PDFPassword != nil {
		p.PDFPassword = strings.TrimSpace(*in.PDFPassword)
	}
	if err := s.papers.Update(ctx, p); err != nil {
		return nil, err
	}
	p.HasPassword = p.PDFPassword != ""
	return p, nil
}

// QuestionInput carries editable question fields.
type QuestionInput struct {
	ContentRichText string
	AnswerRichText  string
	Type            string
	BloomLevel      string
	Difficulty      string
	OBEMapping      string
	Marks           int
}

// UpdateQuestion edits a question within an accessible paper.
func (s *PaperService) UpdateQuestion(ctx context.Context, id uint, user domain.User, in QuestionInput) (*domain.Question, error) {
	q, err := s.authorizeQuestion(ctx, id, user)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ContentRichText) == "" {
		return nil, fmt.Errorf("%w: question text is required", domain.ErrValidation)
	}
	if in.Marks < 0 || in.Marks > 100 {
		return nil, fmt.Errorf("%w: marks must be between 0 and 100", domain.ErrValidation)
	}
	q.ContentRichText = strings.TrimSpace(in.ContentRichText)
	q.AnswerRichText = strings.TrimSpace(in.AnswerRichText)
	q.Type = strings.TrimSpace(in.Type)
	q.BloomLevel = strings.TrimSpace(in.BloomLevel)
	q.Difficulty = strings.TrimSpace(in.Difficulty)
	q.OBEMapping = strings.TrimSpace(in.OBEMapping)
	q.Marks = in.Marks
	if err := s.questions.Update(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

// DeleteQuestion removes a question within an accessible paper.
func (s *PaperService) DeleteQuestion(ctx context.Context, id uint, user domain.User) error {
	if _, err := s.authorizeQuestion(ctx, id, user); err != nil {
		return err
	}
	return s.questions.Delete(ctx, id)
}

// authorizeQuestion loads a question and confirms the caller may access its paper.
func (s *PaperService) authorizeQuestion(ctx context.Context, id uint, user domain.User) (*domain.Question, error) {
	q, err := s.questions.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.papers.Get(ctx, q.PaperID, ownerFilter(user, false, false)); err != nil {
		return nil, err
	}
	return q, nil
}
