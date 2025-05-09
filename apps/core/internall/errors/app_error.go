package errors

type Status int

const (
	NotFound            Status = 404
	BadRequest          Status = 400
	InternalServerError Status = 500
	Unauthenticated     Status = 401
	Unauthorized        Status = 403
)

type AppError struct {
	Status  Status
	Message string
	Err     string
	Data    interface{}
}

func (e AppError) Error() string {
	return e.Message
}
func NewAppError(status Status, message string, err string, data interface{}) AppError {
	return AppError{
		Status:  status,
		Message: message,
		Err:     err,
		Data:    data,
	}
}
