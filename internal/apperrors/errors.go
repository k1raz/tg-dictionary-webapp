package apperrors

import (
	stderrors "errors"
	"fmt"
)

type Code string

const (
	CodeUserInput Code = "user_input"
)

type UserInputError struct {
	Code    Code
	Message string
	Cause   error
}

func NewUserInput(code Code, message string) *UserInputError {
	return &UserInputError{Code: code, Message: message}
}

func UserInputf(code Code, format string, args ...any) *UserInputError {
	return NewUserInput(code, fmt.Sprintf(format, args...))
}

func WrapUserInput(code Code, message string, cause error) *UserInputError {
	return &UserInputError{Code: code, Message: message, Cause: cause}
}

func (e *UserInputError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Code != "" {
		return string(e.Code)
	}
	return string(CodeUserInput)
}

func (e *UserInputError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func (e *UserInputError) Is(target error) bool {
	if e == nil || target == nil {
		return false
	}
	var targetUserInput *UserInputError
	if !stderrors.As(target, &targetUserInput) {
		return false
	}
	if targetUserInput.Code == "" {
		return true
	}
	return e.Code == targetUserInput.Code
}

func IsUserInput(err error) bool {
	var userInput *UserInputError
	return stderrors.As(err, &userInput)
}

func UserMessage(err error, fallback string) string {
	var userInput *UserInputError
	if stderrors.As(err, &userInput) && userInput.Error() != "" {
		return userInput.Error()
	}
	return fallback
}
