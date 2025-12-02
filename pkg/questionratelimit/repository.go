package questionratelimit

import (
	"qna-service/pkg/entities"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type QuestionRateLimitRepository struct {
	db *gorm.DB
}

func NewQuestionRateLimitRepository(db *gorm.DB) *QuestionRateLimitRepository {
	return &QuestionRateLimitRepository{
		db: db,
	}
}

func (r *QuestionRateLimitRepository) GetByUserIdAndEventId(userID uuid.UUID, eventID uuid.UUID) (entities.QuestionRateLimit, error) {
	var questionRateLimit entities.QuestionRateLimit
	err := r.db.First(&questionRateLimit, "user_id = ? AND event_id = ?", userID, eventID).Error
	return questionRateLimit, err
}

func (r *QuestionRateLimitRepository) Create(questionRateLimit entities.QuestionRateLimit) error {
	questionRateLimit.QuestionCount = 1
	questionRateLimit.LastReset = questionRateLimit.LastReset.UTC()

	return r.db.Create(&questionRateLimit).Error
}

func (r *QuestionRateLimitRepository) Update(questionRateLimit entities.QuestionRateLimit) error {
	return r.db.Where("user_id = ? AND event_id = ?", questionRateLimit.UserID, questionRateLimit.EventID).
		Updates(&questionRateLimit).Error
}
