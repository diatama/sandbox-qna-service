package entities

import (
	"time"

	"github.com/google/uuid"
)

type QuestionStatus string

const (
	REJECT    QuestionStatus = "reject"
	DISPLAYED QuestionStatus = "displayed"
	ANSWERED  QuestionStatus = "answered"
	HIDDEN    QuestionStatus = "hidden"
	PENDING   QuestionStatus = "pending"
)

type Question struct {
	QuestionID      uuid.UUID      `json:"question_id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID         uuid.UUID      `json:"event_id" gorm:"type:uuid;not null"`
	UserID          uuid.UUID      `json:"user_id" gorm:"type:uuid;not null"`
	Content         string         `json:"content" gorm:"type:text;not null;check:char_length(content) <= 500"`
	IsAnonymous     bool           `json:"is_anonymous" gorm:"default:false"`
	Status          QuestionStatus `json:"status" gorm:"default:'pending'"`
	LikesCount      int            `json:"likes_count" gorm:"default:0;check:likes_count >= 0"`
	Answer          string         `json:"answer" gorm:"type:text"`
	AnsweredBy      uuid.UUID      `json:"answered_by" gorm:"type:uuid;"`
	AnsweredAt      *time.Time     `json:"answered_at"`
	ModeratedBy     uuid.UUID      `json:"moderated_by" gorm:"type:uuid;"`
	ModeratedAt     *time.Time     `json:"moderated_at"`
	ModerationNotes string         `hson:"moderation_notes" gorm:"type:text"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DisplayedAt     *time.Time     `json:"displayed_at"`
}

// CREATE TABLE questions (
// 	question_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
// 	event_id UUID NOT NULL,
// 	user_id UUID NOT NULL,
// 	content TEXT NOT NULL CHECK (char_length(content) <= 500),
// 	is_anonymous BOOLEAN DEFAULT FALSE,
// 	status ENUM('reject', 'displayed', 'answered', 'hidden', 'pending') DEFAULT 'pending',
// 	likes_count INT DEFAULT 0 CHECK (likes_count >= 0),
// 	answer TEXT,
// 	answered_by UUID,
// 	answered_at TIMESTAMP,
// 	moderated_by UUID,
// 	moderated_at TIMESTAMP,
// 	moderation_notes TEXT,
// 	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
// 	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
// 	displayed_at TIMESTAMP
// );
