package handlers

import (
	"fmt"
	"net/http"
	"os"
	"qna-service/pkg/entities"
	"qna-service/pkg/messages"
	"qna-service/pkg/middleware"
	"qna-service/pkg/question"
	"qna-service/pkg/questionratelimit"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// To Do: Move this section into helper / util
func isContainBadWord(sentences string) bool {
	var badWords = []string{"kata1", "kata2", "kata3"}
	contentLoweredCase := strings.ToLower(sentences)

	for _, badWord := range badWords {
		if strings.Contains(contentLoweredCase, badWord) {
			return true
		}
	}

	return false
}

func LoadAllQuestions(service *question.QuestionService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		questions, err := service.GetAllQuestions()
		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": false, "message": "Failed to load questions"})
		}
		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  true,
			"message": "Questions loaded successfully",
			"data":    questions,
		})
	}
}

func LoadQuestionById(service *question.QuestionService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		questionID := ctx.Params("id")
		question, err := service.GetQuestionByID(questionID)

		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
		}

		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  true,
			"message": "Question loaded successfully",
			"data":    question,
		})
	}
}

func LoadQuestionByEvent(service *question.QuestionService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  true,
			"message": "Question by event loaded",
		})
	}
}

func CreateQuestion(service *question.QuestionService, rateLimitService *questionratelimit.QuestionRateLimitService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		var question entities.Question

		if err := ctx.BodyParser(&question); err != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": false, "error": "Invalid request body"})
		}

		claims, _ := middleware.GetUserClaims(ctx)

		// Make api request into `event service` to validate event existence
		client := &http.Client{Timeout: 10 * time.Second}
		eventUrl := fmt.Sprintf("%s/event/%s", os.Getenv("EVENT_SERVICE"), question.EventID)
		eventReq, eventErr := http.NewRequest("GET", eventUrl, nil)

		if eventErr != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Failed to create request."})
		}

		eventResponse, errResponse := client.Do(eventReq)
		if errResponse != nil {
			return ctx.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": true, "message": "Could not connect into `event service`."})
		}
		defer eventResponse.Body.Close()

		// Check if event not exist
		if eventResponse.StatusCode == fiber.StatusNotFound {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Selected `event_id` is not valid."})
		}

		// Check if event service return an error
		if eventResponse.StatusCode != http.StatusOK {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Event service returned an error"})
		}

		// To Do: Rate Limiting Check
		questionLimit, _ := rateLimitService.GetByUserIdAndEventId(claims.UID, question.EventID)
		maxQuestion, _ := strconv.Atoi(os.Getenv("MAX_QUESTIONS_PER_EVENT"))

		if questionLimit.QuestionCount >= maxQuestion {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Question limit reached"})
		}

		question.UserID = claims.UID

		// Content Moderation
		if isContainBadWord(question.Content) {
			question.Status = entities.REJECT
		}

		// Create the question
		err := service.CreateQuestion(question)

		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": err.Error()})
		}

		// Create or Update Rate Limit for current event
		if questionLimit.QuestionCount == 0 { // Create new Limit record
			rateLimitService.CreateQuestionLimit(questionLimit)

		} else { // Update the limit. Increase the count.
			questionLimit.QuestionCount += 1

			rateLimitService.UpdateQuestionLimit(questionLimit)
		}

		// Publish Event
		messages.QuestionSubmitted(question)

		return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Question created successfully", "data": question})
	}
}

func UpdateQuestion(service *question.QuestionService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		questionID := ctx.Params("id")
		question, err := service.GetQuestionByID(questionID)

		if err != nil {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Question not valid"})
		}

		claims, _ := middleware.GetUserClaims(ctx)

		// Check if current user is the owner of question or not (for Participant only)
		if claims.Role == "Participant" && claims.UID != question.UserID {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": true, "message": "You're not eligble to update the question."})
		}

		// Check question status, is still editable ?
		if question.Status != entities.PENDING {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error":   true,
				"message": "This question is currently not editable.",
				"data":    question.Status,
			})
		}

		type UpdateInput struct {
			Content     string `json:"content"`
			IsAnonymous bool   `json:"is_anonymous"`
		}

		var payload UpdateInput

		if inputErr := ctx.BodyParser(&payload); inputErr != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
		}

		question.Content = payload.Content
		question.IsAnonymous = payload.IsAnonymous

		updateErr := service.Update(question)

		if updateErr != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": updateErr.Error()})
		}

		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{"status": true, "message": "Question updated successfully"})
	}
}

func DeleteQuestion(service *question.QuestionService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		questionID := ctx.Params("id")
		_, err := service.GetQuestionByID(questionID)

		if err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": "Question not valid"})
		}

		// claims, _ := middleware.GetUserClaims(ctx)

		// To Do: Check ownership and role before deleting the question
		service.DeleteQuestion(questionID)

		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{"status": true, "message": "Question deleted successfully"})
	}
}

func ModerateQuestion(service *question.QuestionService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		questionID := ctx.Params("id")
		question, err := service.GetQuestionByID(questionID)

		// Question not valid ?
		if err != nil {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Question not valid"})
		}

		// Check if Current user is Admin or Not
		claims, _ := middleware.GetUserClaims(ctx)
		if claims.Role != "Admin" {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": true, "message": "You're not eligble to moderate the question."})
		}

		// Update the status
		type StatusInput struct {
			Status string `json:"status"`
			Notes  string `json:"notes"`
		}

		var payload StatusInput

		if inputErr := ctx.BodyParser(&payload); inputErr != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
		}

		if payload.Status == "" {
			return ctx.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": true, "message": "Status field is required and cannot be empty"})
		}

		var moderatedAt time.Time = time.Now()

		// To Do: Validate Status exist in const in entities.question

		question.Status = entities.QuestionStatus(payload.Status)
		question.ModeratedBy = claims.UID
		question.ModeratedAt = &moderatedAt
		question.ModerationNotes = payload.Notes

		moderateErr := service.Update(question)

		if moderateErr != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": moderateErr.Error()})
		}

		// Publish event `question.moderated`
		messages.QuestionModerated(question)

		// Return response
		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Question status moderated successfully."})
	}
}

func AnswerQuestion(service *question.QuestionService) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		questionID := ctx.Params("id")
		question, err := service.GetQuestionByID(questionID)

		// Question not valid ?
		if err != nil {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": true, "message": "Question not valid"})
		}

		// Check if Current user is Admin or Not
		claims, _ := middleware.GetUserClaims(ctx)
		if claims.Role != "Admin" {
			return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": true, "message": "You're not eligble to answer the question."})
		}

		// Update the status
		type StatusInput struct {
			Answer string `json:"answer"`
		}

		var payload StatusInput

		if inputErr := ctx.BodyParser(&payload); inputErr != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "message": "Invalid request body"})
		}

		if payload.Answer == "" {
			return ctx.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": true, "message": "Answer field is required and cannot be empty"})
		}

		// To Do: Check if question.Status already "ANSWERED"

		var answeredAt time.Time = time.Now()

		question.Status = entities.ANSWERED
		question.Answer = payload.Answer
		question.AnsweredBy = claims.UID
		question.AnsweredAt = &answeredAt

		anwerErr := service.Update(question)

		if anwerErr != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "message": anwerErr.Error()})
		}

		// Publish Event `question.moderated`
		messages.QuestionModerated(question)

		// Return response
		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Question answered successfully."})
	}
}
