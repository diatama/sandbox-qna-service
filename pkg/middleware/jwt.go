package middleware

import (
	"errors"
	"os"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type CustomClaims struct {
	UID      uuid.UUID `json:"uid"`
	Role     string    `json:"role"`
	Username string    `json:"username"`
	jwt.RegisteredClaims
}

func JWTProtected() func(*fiber.Ctx) error {
	return jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte(os.Getenv("JWT_SECRET"))},
		ContextKey: "user",
		Claims:     &CustomClaims{},
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			return ctx.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "Unauthorized.",
			})
		},
	})
}

func GetUserClaims(ctx *fiber.Ctx) (*CustomClaims, error) {
	user := ctx.Locals("user")
	if user == nil {
		return nil, errors.New("user not found in context")
	}

	token, ok := user.(*jwt.Token)
	if !ok {
		return nil, errors.New("invalid token format")
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok {
		return nil, errors.New("invalid claims format")
	}

	return claims, nil
}
