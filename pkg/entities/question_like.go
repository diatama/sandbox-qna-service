package entities

import (
	"time"

	"github.com/google/uuid"
)

type QuestionLike struct {
	LikeID     uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	QuestionID uuid.UUID `gorm:"type:uuid;not null;references:QuestionID;constraint:OnDelete:CASCADE"`
	UserID     uuid.UUID `gorm:"type:uuid;not null"`
	CreatedAt  time.Time
}

// CREATE TABLE question_likes (
// 	like_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
// 	question_id UUID NOT NULL REFERENCES questions(question_id) ON DELETE CASCADE,
// 	user_id UUID NOT NULL,
// 	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
// 	UNIQUE (question_id, user_id)
// );
