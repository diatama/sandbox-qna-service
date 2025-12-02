package main

import (
	"os"
	"qna-service/api/routes"
	"qna-service/pkg/entities"
	"qna-service/pkg/question"
	"qna-service/pkg/questionratelimit"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Begin with loading .env file
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	// Database Configuration
	dsn := os.Getenv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Err: Couldn't connect to database.")
	}

	// Migrate the tables
	db.AutoMigrate(
		&entities.Question{},
		&entities.QuestionLike{},
		&entities.QuestionRateLimit{},
	)

	// Load Repositories
	questionRepository := question.NewQuestionRepository(db)
	questionRateLimitRepository := questionratelimit.NewQuestionRateLimitRepository(db)

	// Load Services
	questionService := question.NewQuestionService(questionRepository)
	questioRateLimitService := questionratelimit.NewQuestionRateLimitService(questionRateLimitRepository)

	// Init Fiber
	app := fiber.New()
	api := app.Group("/api/v1")

	// Health Check
	api.Get("/health-check", func(ctx *fiber.Ctx) error {
		return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "Service up and running",
		})
	})

	// Load All Routes
	routes.QuestionRoutes(api, questionService, questioRateLimitService)

	// 404 Handler
	app.Use(func(ctx *fiber.Ctx) error {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "Not found",
		})
	})

	// Listen on Defined Port
	app.Listen(":" + os.Getenv("PORT"))
}
