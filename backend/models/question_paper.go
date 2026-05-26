package models

import (
	"time"

	"gorm.io/gorm"
)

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
	InstitutionType string `json:"institution_type"` // e.g. college
	InstitutionName string `json:"institution_name"`
	Program         string `json:"program"`
	CourseCode      string `json:"course_code"`
	CourseName      string `json:"course_name"`

	Status   string `json:"status"`   // e.g. "draft", "completed"
	Password string `json:"password"` // PDF generation password

	// Storing generation settings like Bloom levels, difficulty, language, etc.
	SettingsJSON string `json:"settings_json" gorm:"type:text"`

	Questions []Question `json:"questions" gorm:"foreignKey:PaperID"`
}
