package domain

import (
	"time"
)

// Article is representing the Article data struct
type Article struct {
	ID        int64     `json:"id" bson:"_id"`
	Title     string    `json:"title" bson:"title" validate:"required"`
	Content   string    `json:"content" bson:"content" validate:"required"`
	Author    Author    `json:"author" bson:"author"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}
