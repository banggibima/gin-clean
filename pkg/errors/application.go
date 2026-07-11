package errors

type ApplicationError struct {
	Message string
	Code    string
}

func NewApplicationError(message string, code string) *ApplicationError {
	return &ApplicationError{
		Message: message,
		Code:    code,
	}
}

func (e *ApplicationError) Error() string {
	return e.Message
}

func NotFound(message string) *ApplicationError {
	return NewApplicationError(message, "NOT_FOUND")
}

func Conflict(message string) *ApplicationError {
	return NewApplicationError(message, "CONFLICT")
}

func Unauthorized(message string) *ApplicationError {
	return NewApplicationError(message, "UNAUTHORIZED")
}

func BadRequest(message string) *ApplicationError {
	return NewApplicationError(message, "BAD_REQUEST")
}
