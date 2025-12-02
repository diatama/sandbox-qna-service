package question

import (
	"qna-service/pkg/entities"

	"gorm.io/gorm"
)

type QuestionRepository struct {
	db *gorm.DB
}

func NewQuestionRepository(db *gorm.DB) *QuestionRepository {
	return &QuestionRepository{
		db: db,
	}
}

func (r *QuestionRepository) GetAll() ([]entities.Question, error) {
	var questions []entities.Question
	err := r.db.Find(&questions).Error
	return questions, err
}

func (r *QuestionRepository) Create(question entities.Question) error {
	return r.db.Create(&question).Error
}

func (r *QuestionRepository) Read(questionID string) (entities.Question, error) {
	var question entities.Question
	err := r.db.First(&question, "question_id = ?", questionID).Error
	return question, err
}

func (r *QuestionRepository) Update(question entities.Question) error {
	return r.db.Where("question_id = ?", question.QuestionID).
		Updates(&question).Error
}

func (r *QuestionRepository) Delete(questionID string) error {
	var question entities.Question
	r.db.First(&question, "question_id = ?", questionID)

	return r.db.Delete(&question).Error
}
