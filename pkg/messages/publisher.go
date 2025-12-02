package messages

import (
	"context"
	"encoding/json"
	"os"
	"qna-service/pkg/entities"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

func QuestionSubmitted(question entities.Question) {
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:  []string{os.Getenv("KAFKA_URL")},
		Topic:    "question.submitted",
		Balancer: &kafka.LeastBytes{},
	})
	defer writer.Close()

	type QuestionSubmittedEvent struct {
		QuestionID  uuid.UUID `json:"question_id"`
		EventID     uuid.UUID `json:"event_id"`
		UserID      uuid.UUID `json:"user_id"`
		Content     string    `json:"content"`
		IsAnonymous bool      `json:"is_anonymous"`
		Timestamp   time.Time `json:"timestamp"`
	}

	messagePayload := QuestionSubmittedEvent{
		QuestionID:  question.QuestionID,
		EventID:     question.EventID,
		UserID:      question.UserID,
		Content:     question.Content,
		IsAnonymous: question.IsAnonymous,
	}

	jsonPayload, err := json.Marshal(messagePayload)

	if err != nil {
		panic("Failed to make json payload for `Publish Question Submitted`.")
	}

	writer.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(question.QuestionID.String()),
		Value: jsonPayload,
	})
}

func QuestionModerated(question entities.Question) {
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:  []string{os.Getenv("KAFKA_URL")},
		Topic:    "question.moderated",
		Balancer: &kafka.LeastBytes{},
	})
	defer writer.Close()

	type QuestionModeratedEvent struct {
		QuestionID  uuid.UUID               `json:"question_id"`
		Status      entities.QuestionStatus `json:"status"`
		ModeratedBy uuid.UUID               `json:"moderated_by"`
		Timestamp   time.Time               `json:"timestamp"`
	}

	messagePayload := QuestionModeratedEvent{
		QuestionID:  question.QuestionID,
		Status:      question.Status,
		ModeratedBy: question.ModeratedBy,
	}

	jsonPayload, err := json.Marshal(messagePayload)

	if err != nil {
		panic("Failed to make json payload for `Publish Question Moderated`.")
	}

	writer.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(question.QuestionID.String()),
		Value: jsonPayload,
	})
}

func QuestionAnswered(question entities.Question) {
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:  []string{os.Getenv("KAFKA_URL")},
		Topic:    "question.moderated",
		Balancer: &kafka.LeastBytes{},
	})
	defer writer.Close()

	type QuestionAnsweredEvent struct {
		QuestionID uuid.UUID `json:"question_id"`
		Answer     string    `json:"answer"`
		AnsweredBy uuid.UUID `json:"answered_by"`
		Timestamp  time.Time `json:"timestamp"`
	}

	messagePayload := QuestionAnsweredEvent{
		QuestionID: question.QuestionID,
		Answer:     question.Answer,
		AnsweredBy: question.AnsweredBy,
	}

	jsonPayload, err := json.Marshal(messagePayload)

	if err != nil {
		panic("Failed to make json payload for `Publish Question Answered`.")
	}

	writer.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(question.QuestionID.String()),
		Value: jsonPayload,
	})
}
