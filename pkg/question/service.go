package question

import (
	"qna-service/pkg/entities"
)

type QuestionRepositoryInterface interface {
	GetAll() ([]entities.Question, error)
	Create(question entities.Question) error
	Read(questionID string) (entities.Question, error)
	Update(question entities.Question) error
	Delete(questionID string) error
}

type QuestionService struct {
	repository QuestionRepositoryInterface
}

func NewQuestionService(repository QuestionRepositoryInterface) *QuestionService {
	return &QuestionService{repository: repository}
}

func (s *QuestionService) GetAllQuestions() ([]entities.Question, error) {
	return s.repository.GetAll()
}

func (s *QuestionService) GetQuestionByID(questionID string) (entities.Question, error) {
	return s.repository.Read(questionID)
}

func (s *QuestionService) CreateQuestion(question entities.Question) error {
	return s.repository.Create(question)
}

func (s *QuestionService) Update(question entities.Question) error {
	return s.repository.Update(question)
}

func (s *QuestionService) DeleteQuestion(questionID string) error {
	return s.repository.Delete(questionID)
}
