package handler

import (
	"bank/errs"
	"errors"

	"github.com/gofiber/fiber/v3"
)

func HandlerError(c fiber.Ctx, err error) error {
	code := 500
	message := "Internal Server Error"

	var appErr *errs.AppError
	var fiberErr *fiber.Error
	switch {
	case errors.As(err, &appErr):
		code = appErr.Code
		message = appErr.Message
	case errors.As(err, &fiberErr):
		code = fiberErr.Code
		message = fiberErr.Message
	default:
		message = err.Error()
	}
	return c.Status(code).JSON(fiber.Map{
		"code":  code,
		"error": message,
	})
}
