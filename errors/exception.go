package errors

import "fmt"

type ErrorCode string

const (
	ErrorCodeNotFound       ErrorCode = "NOT_FOUND"
	ErrorCodeInvalidRequest ErrorCode = "INVALID_REQUEST"
	ErrorCodeInternal       ErrorCode = "INTERNAL_ERROR"
	ErrorAlreadyBooked      ErrorCode = "ALREADY_BOOKED"
)

var errorCodeStatus = map[ErrorCode]int{
	ErrorCodeNotFound:       404,
	ErrorCodeInvalidRequest: 400,
	ErrorCodeInternal:       500,
	ErrorAlreadyBooked:      400,
}

type Exception struct {
	Code       ErrorCode
	Message    string
	StatusCode int
}

func NewException(code ErrorCode, message string) *Exception {
	return &Exception{
		Code:       code,
		Message:    message,
		StatusCode: errorCodeStatus[code],
	}
}

func (e *Exception) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}
