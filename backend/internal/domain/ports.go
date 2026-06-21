package domain

import "context"

// ---- Repository ports (data access abstractions) ----

// UserRepository persists and retrieves users.
type UserRepository interface {
	Create(ctx context.Context, u *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id uint) (*User, error)
}

// PaperFilter scopes paper queries by role/ownership.
type PaperFilter struct {
	OwnerID          uint // when non-zero, restrict to this owner
	PreloadQuestions bool
	PreloadTemplate  bool
}

// PaperRepository persists and retrieves question papers.
type PaperRepository interface {
	Create(ctx context.Context, p *QuestionPaper) error
	Update(ctx context.Context, p *QuestionPaper) error
	Get(ctx context.Context, id uint, f PaperFilter) (*QuestionPaper, error)
	List(ctx context.Context, f PaperFilter) ([]QuestionPaper, error)
	ReplaceQuestions(ctx context.Context, paperID uint, qs []Question) ([]Question, error)
}

// QuestionRepository persists and retrieves individual questions.
type QuestionRepository interface {
	FindByID(ctx context.Context, id uint) (*Question, error)
	Update(ctx context.Context, q *Question) error
	Delete(ctx context.Context, id uint) error
}

// TemplateRepository persists and retrieves templates.
type TemplateRepository interface {
	Create(ctx context.Context, t *Template) error
	Update(ctx context.Context, t *Template) error
	FindByID(ctx context.Context, id uint) (*Template, error)
	FindByName(ctx context.Context, name string) (*Template, error)
	List(ctx context.Context) ([]Template, error)
	Delete(ctx context.Context, id uint) error
	FirstOrCreateByName(ctx context.Context, t *Template) error
}

// ---- Service ports (business capability abstractions) ----

// PDFRenderer turns a structured paper document into raw PDF bytes.
// Implementations may use any engine (e.g. headless Chromium). This is the
// Strategy seam that keeps the rendering technology swappable.
type PDFRenderer interface {
	Render(ctx context.Context, doc PaperDocument) ([]byte, error)
}

// PDFEncryptor applies role-based password protection to a PDF.
type PDFEncryptor interface {
	// Protect returns an encrypted copy. userPassword grants restricted
	// (print-only) access for teachers; ownerPassword grants full access for
	// the principal/admin. If both are empty the input is returned unchanged.
	Protect(in []byte, userPassword, ownerPassword string) ([]byte, error)
}
