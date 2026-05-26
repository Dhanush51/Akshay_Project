package models

import (
	"time"

	"gorm.io/gorm"
)

type Question struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	PaperID uint `json:"paper_id"`

	ContentRichText string `json:"content_rich_text" gorm:"type:text"`
	AnswerRichText  string `json:"answer_rich_text" gorm:"type:text"`

	Type       string `json:"type"`        // e.g. "MCQ", "Short Answer", "Long Essay"
	BloomLevel string `json:"bloom_level"` // e.g. "Understanding", "Applying"
	Difficulty string `json:"difficulty"`  // e.g. "Easy", "Medium", "Challenging"
	OBEMapping string `json:"obe_mapping"` // e.g. "CO1, CO2"

	Marks       int    `json:"marks"`
	Part        string `json:"part"`                          // e.g. "Part A"
	ImageBase64 string `json:"image_base64" gorm:"type:text"` // Base64 encoding of embedded excel image
}
