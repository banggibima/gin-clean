package errors

type InfrastructureError struct {
	Message string
}

func NewInfrastructureError(message string) *InfrastructureError {
	return &InfrastructureError{
		Message: message,
	}
}

func (e *InfrastructureError) Error() string {
	return e.Message
}
