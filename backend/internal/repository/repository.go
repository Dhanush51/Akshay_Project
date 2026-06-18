// Package repository contains GORM-backed implementations of the domain
// repository ports. These are the only place that knows about GORM.
package repository

import (
	"context"
	"errors"

	"github.com/akshay/obe-backend/internal/domain"
	"gorm.io/gorm"
)

func wrapNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	return err
}

// ---- User ----

type userRepo struct{ db *gorm.DB }

// NewUserRepository builds a UserRepository.
func NewUserRepository(db *gorm.DB) domain.UserRepository { return &userRepo{db} }

func (r *userRepo) Create(ctx context.Context, u *domain.User) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {
		return nil, wrapNotFound(err)
	}
	return &u, nil
}

func (r *userRepo) FindByID(ctx context.Context, id uint) (*domain.User, error) {
	var u domain.User
	if err := r.db.WithContext(ctx).First(&u, id).Error; err != nil {
		return nil, wrapNotFound(err)
	}
	return &u, nil
}

// ---- Paper ----

type paperRepo struct{ db *gorm.DB }

// NewPaperRepository builds a PaperRepository.
func NewPaperRepository(db *gorm.DB) domain.PaperRepository { return &paperRepo{db} }

func (r *paperRepo) scope(ctx context.Context, f domain.PaperFilter) *gorm.DB {
	q := r.db.WithContext(ctx).Model(&domain.QuestionPaper{})
	if f.PreloadQuestions {
		q = q.Preload("Questions", func(d *gorm.DB) *gorm.DB { return d.Order("position asc, id asc") })
	}
	if f.PreloadTemplate {
		q = q.Preload("Template")
	}
	if f.OwnerID != 0 {
		q = q.Where("user_id = ?", f.OwnerID)
	}
	return q
}

func (r *paperRepo) Create(ctx context.Context, p *domain.QuestionPaper) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *paperRepo) Update(ctx context.Context, p *domain.QuestionPaper) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *paperRepo) Get(ctx context.Context, id uint, f domain.PaperFilter) (*domain.QuestionPaper, error) {
	var p domain.QuestionPaper
	if err := r.scope(ctx, f).First(&p, id).Error; err != nil {
		return nil, wrapNotFound(err)
	}
	return &p, nil
}

func (r *paperRepo) List(ctx context.Context, f domain.PaperFilter) ([]domain.QuestionPaper, error) {
	var ps []domain.QuestionPaper
	if err := r.scope(ctx, f).Order("created_at desc").Find(&ps).Error; err != nil {
		return nil, err
	}
	return ps, nil
}

func (r *paperRepo) ReplaceQuestions(ctx context.Context, paperID uint, qs []domain.Question) ([]domain.Question, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("paper_id = ?", paperID).Delete(&domain.Question{}).Error; err != nil {
			return err
		}
		for i := range qs {
			qs[i].PaperID = paperID
			qs[i].Position = i + 1
			if err := tx.Create(&qs[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return qs, err
}

// ---- Question ----

type questionRepo struct{ db *gorm.DB }

// NewQuestionRepository builds a QuestionRepository.
func NewQuestionRepository(db *gorm.DB) domain.QuestionRepository { return &questionRepo{db} }

func (r *questionRepo) FindByID(ctx context.Context, id uint) (*domain.Question, error) {
	var q domain.Question
	if err := r.db.WithContext(ctx).First(&q, id).Error; err != nil {
		return nil, wrapNotFound(err)
	}
	return &q, nil
}

func (r *questionRepo) Update(ctx context.Context, q *domain.Question) error {
	return r.db.WithContext(ctx).Save(q).Error
}

func (r *questionRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Question{}, id).Error
}

// ---- Template ----

type templateRepo struct{ db *gorm.DB }

// NewTemplateRepository builds a TemplateRepository.
func NewTemplateRepository(db *gorm.DB) domain.TemplateRepository { return &templateRepo{db} }

func (r *templateRepo) Create(ctx context.Context, t *domain.Template) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *templateRepo) Update(ctx context.Context, t *domain.Template) error {
	return r.db.WithContext(ctx).Save(t).Error
}

func (r *templateRepo) FindByID(ctx context.Context, id uint) (*domain.Template, error) {
	var t domain.Template
	if err := r.db.WithContext(ctx).First(&t, id).Error; err != nil {
		return nil, wrapNotFound(err)
	}
	return &t, nil
}

func (r *templateRepo) FindByName(ctx context.Context, name string) (*domain.Template, error) {
	var t domain.Template
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&t).Error; err != nil {
		return nil, wrapNotFound(err)
	}
	return &t, nil
}

func (r *templateRepo) List(ctx context.Context) ([]domain.Template, error) {
	var ts []domain.Template
	if err := r.db.WithContext(ctx).Order("name asc").Find(&ts).Error; err != nil {
		return nil, err
	}
	return ts, nil
}

func (r *templateRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Template{}, id).Error
}

func (r *templateRepo) FirstOrCreateByName(ctx context.Context, t *domain.Template) error {
	return r.db.WithContext(ctx).Where("name = ?", t.Name).FirstOrCreate(t).Error
}
