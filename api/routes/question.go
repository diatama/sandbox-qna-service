package routes

import (
	"qna-service/api/handlers"
	"qna-service/pkg/middleware"
	"qna-service/pkg/question"
	"qna-service/pkg/questionratelimit"

	"github.com/gofiber/fiber/v2"
)

func QuestionRoutes(api fiber.Router, questionService *question.QuestionService, rateLimitService *questionratelimit.QuestionRateLimitService) {

	// Submit Question
	api.Post("/questions", middleware.JWTProtected(), handlers.CreateQuestion(questionService, rateLimitService))

	// List questions (with filters)
	api.Get("/questions", middleware.JWTProtected(), handlers.LoadAllQuestions(questionService))

	// Get question detail
	api.Get("/questions/:id", middleware.JWTProtected(), handlers.LoadQuestionById(questionService))

	// Update question
	api.Patch("/questions/:id", middleware.JWTProtected(), handlers.UpdateQuestion(questionService))

	// Delete question
	api.Delete("/questions/:id", middleware.JWTProtected(), handlers.DeleteQuestion(questionService))

	// Moderate Question (admin)
	api.Patch("/questions/:id/status", middleware.JWTProtected(), handlers.ModerateQuestion(questionService))

	// Answer question (admin)
	api.Post("/questions/:id/answer", middleware.JWTProtected(), handlers.AnswerQuestion(questionService))

	// List questions by event (Pagination)
	api.Get("/events/:id/questions", middleware.JWTProtected(), handlers.LoadQuestionByEvent(questionService))

	// Live display
	// api.Get("/questions/live/:event_id", middleware.JWTProtected(), handlers.LoadQuestionForLiveDisplay(questionService))

	// Like question
	// api.Post("/questions/:id/like", middleware.JWTProtected(), handlers.LikeQuestion(questionService))

	// Unlike question
	// api.Delete("/questions/:id/like", middleware.JWTProtected(), handlers.UnlikeQuestion(questionService))

	// Get list of users who liked
	// api.Get("/questions/:id/likes", middleware.JWTProtected(), handlers.LoadWhoLikeQuestion(questionService))
}
