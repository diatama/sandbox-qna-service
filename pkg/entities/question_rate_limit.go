package entities

import (
	"time"

	"github.com/google/uuid"
)

type QuestionRateLimit struct {
	UserID        uuid.UUID `json:"user_id"`
	EventID       uuid.UUID `json:"event_id"`
	QuestionCount int       `json:"question_count"`
	LastReset     time.Time `json:"last_reset"`
}

// CREATE TABLE question_rate_limits (
//     user_id UUID NOT NULL,
//     event_id UUID NOT NULL,
//     question_count INT DEFAULT 0,
//     last_reset TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
//     PRIMARY KEY (user_id, event_id)
// );
