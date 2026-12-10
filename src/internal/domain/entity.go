package domain

import (
	"time"
	"uuid"
)

type Entity struct {
	ID        uuid.UUID `gorm:"primaryKey;type:uuid;<-:create"`
	CreatedAt time.Time `gorm:"<-:create"`
	UpdatedAt time.Time `gorm:"<-:update"`
}
