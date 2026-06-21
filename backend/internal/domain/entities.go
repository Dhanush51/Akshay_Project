// Package domain holds the core business entities and the port interfaces
// (repositories and services). It has no dependency on frameworks, the database
// driver, or transport details, which keeps the business rules isolated and
// testable (Dependency Inversion Principle).
package domain

import (
	"time"

	"gorm.io/gorm"
)

// Role constants for the role-based access model.
const (
	RoleTeacher = "teacher"
	RoleAdmin   = "admin" // "principal" maps to the admin role.
)

// Supported question-paper languages.
const (
	LangEnglish = "english"
	LangKannada = "kannada"
	LangHindi   = "hindi"
)

// User is an authenticated account. Passwords are stored as bcrypt hashes and
// never serialised to JSON.
type User struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Name         string `json:"name"`
	Email        string `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string `gorm:"column:password" json:"-"`
	Role         string `gorm:"default:'teacher'" json:"role"`
}

// Template describes a reusable paper structure (sections, marks, time).
type Template struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Name          string `json:"name"`
	Description   string `json:"description"`
	AllottedTime  int    `json:"allotted_time"` // minutes
	TotalMarks    int    `json:"total_marks"`
	StructureJSON string `json:"structure_json" gorm:"type:text"`
}

// QuestionPaper is a generated assessment owned by a user.
type QuestionPaper struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID uint `json:"user_id"`
	User   User `json:"-" gorm:"foreignKey:UserID"`

	TemplateID uint     `json:"template_id"`
	Template   Template `json:"-" gorm:"foreignKey:TemplateID"`

	Name            string `json:"name"`
	InstitutionName string `json:"institution_name"`
	Program         string `json:"program"`
	CourseName      string `json:"course_name"`
	Language        string `json:"language"` // english | kannada | hindi

	Status string `json:"status"` // draft | completed

	// PDFPassword is the per-paper "user" password applied at export time.
	// It is the teacher's open/print password. Never returned in JSON.
	PDFPassword string `gorm:"column:pdf_password" json:"-"`
	// HasPassword is a derived, safe flag the API can expose to the UI.
	HasPassword bool `gorm:"-" json:"has_password"`

	SettingsJSON string `json:"settings_json" gorm:"type:text"`

	Questions []Question `json:"questions" gorm:"foreignKey:PaperID"`
}

// Question is a single item within a paper.
type Question struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	PaperID uint `json:"paper_id"`

	ContentRichText string `json:"content_rich_text" gorm:"type:text"`
	AnswerRichText  string `json:"answer_rich_text" gorm:"type:text"`

	Type       string `json:"type"`
	BloomLevel string `json:"bloom_level"`
	Difficulty string `json:"difficulty"`
	OBEMapping string `json:"obe_mapping"`

	Marks       int    `json:"marks"`
	Position    int    `json:"position"`
	ImageBase64 string `json:"image_base64" gorm:"type:text"`
}

// AfterFind populates derived, JSON-safe flags without leaking secrets.
func (p *QuestionPaper) AfterFind(*gorm.DB) error {
	p.HasPassword = p.PDFPassword != ""
	return nil
}

// IsAdmin reports whether the user has admin (principal) privileges.
func (u User) IsAdmin() bool { return u.Role == RoleAdmin }
