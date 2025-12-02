package questionratelimit

import (
	"qna-service/pkg/entities"

	"github.com/google/uuid"
)

type QuestionRateLimitRepositoryInterface interface {
	GetByUserIdAndEventId(userID uuid.UUID, eventID uuid.UUID) (entities.QuestionRateLimit, error)
	Create(questionRateLimit entities.QuestionRateLimit) error
	Update(questionRateLimit entities.QuestionRateLimit) error
}

type QuestionRateLimitService struct {
	repository QuestionRateLimitRepositoryInterface
}

func NewQuestionRateLimitService(repository QuestionRateLimitRepositoryInterface) *QuestionRateLimitService {
	return &QuestionRateLimitService{repository: repository}
}

func (s *QuestionRateLimitService) GetByUserIdAndEventId(userID uuid.UUID, eventID uuid.UUID) (entities.QuestionRateLimit, error) {
	return s.repository.GetByUserIdAndEventId(userID, eventID)
}

func (s *QuestionRateLimitService) CreateQuestionLimit(questionLimit entities.QuestionRateLimit) error {
	return s.repository.Create(questionLimit)
}

func (s *QuestionRateLimitService) UpdateQuestionLimit(questionLimit entities.QuestionRateLimit) error {
	return s.repository.Update(questionLimit)
}
