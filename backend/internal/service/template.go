package service

import (
	"context"

	"github.com/akshay/obe-backend/internal/domain"
)

// TemplateService manages paper templates.
type TemplateService struct {
	templates domain.TemplateRepository
}

// NewTemplateService builds a TemplateService.
func NewTemplateService(templates domain.TemplateRepository) *TemplateService {
	return &TemplateService{templates: templates}
}

// List returns all templates.
func (s *TemplateService) List(ctx context.Context) ([]domain.Template, error) {
	return s.templates.List(ctx)
}

// Get returns one template.
func (s *TemplateService) Get(ctx context.Context, id uint) (*domain.Template, error) {
	return s.templates.FindByID(ctx, id)
}

// Create stores a new template.
func (s *TemplateService) Create(ctx context.Context, t *domain.Template) error {
	return s.templates.Create(ctx, t)
}

// Update modifies a template.
func (s *TemplateService) Update(ctx context.Context, id uint, in *domain.Template) (*domain.Template, error) {
	t, err := s.templates.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	t.Name = in.Name
	t.Description = in.Description
	t.AllottedTime = in.AllottedTime
	t.TotalMarks = in.TotalMarks
	t.StructureJSON = in.StructureJSON
	if err := s.templates.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// Delete removes a template.
func (s *TemplateService) Delete(ctx context.Context, id uint) error {
	return s.templates.Delete(ctx, id)
}
