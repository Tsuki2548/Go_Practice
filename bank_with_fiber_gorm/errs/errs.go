package errs

import "errors"

type AppError struct {
	Code    int
	Message string
}

var ErrInsufficientFunds = errors.New("balance not enough")
var ErrAccountNotFound = errors.New("account not found")

func (e *AppError) Error() string {
	return e.Message
}

func NewNotFoundError(message string) *AppError {
	return &AppError{
		Code:    404,
		Message: message,
	}
}

func NewBadRequestError(message string) *AppError {
	return &AppError{
		Code:    400,
		Message: message,
	}
}

func NewConflictError(message string) *AppError {
	return &AppError{
		Code:    409,
		Message: message,
	}
}

func NewUnexpectedError(message string) *AppError {
	return &AppError{
		Code:    500,
		Message: message,
	}
}
