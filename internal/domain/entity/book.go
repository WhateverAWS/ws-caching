package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Book struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	CreatedAt *time.Time `gorm:"type:timestamp;autoCreateTime"`
	UpdatedAt *time.Time `gorm:"type:timestamp;autoUpdateTime"`
	Title     string     `gorm:"type:varchar(255);not null"`
	Author    string     `gorm:"type:varchar(255);not null"`
	Synopsis string `gorm:"type:text"`
}

func (b *Book) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return
}
