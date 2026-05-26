package models

import (
	"time"

	"gorm.io/gorm"
)

type Template struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Name          string `json:"name"`
	Description   string `json:"description"`
	AllottedTime  int    `json:"allotted_time"` // in minutes
	TotalMarks    int    `json:"total_marks"`
	StructureJSON string `json:"structure_json" gorm:"type:text"` // JSON representation of parts & question types
}
