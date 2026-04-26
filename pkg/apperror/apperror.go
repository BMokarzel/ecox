package apperror

// AppError is the application error interface.
// All errors returned from service and repository layers should implement this.
type AppError interface {
	error
	Code() int
	Message() string
	Unwrap() error
	Is(target error) bool
}

type appError struct {
	code    int
	message string
	cause   error
}

// New creates a new AppError with the given HTTP status code and message.
func New(code int, message string) AppError {
	return &appError{code: code, message: message}
}

// Wrap creates a new AppError wrapping an existing error.
func Wrap(cause error, code int, message string) AppError {
	return &appError{code: code, message: message, cause: cause}
}

func (e *appError) Error() string   { return e.message }
func (e *appError) Code() int       { return e.code }
func (e *appError) Message() string { return e.message }
func (e *appError) Unwrap() error   { return e.cause }

// Is matches errors by HTTP status code, enabling errors.Is(err, ErrNotFound).
func (e *appError) Is(target error) bool {
	t, ok := target.(*appError)
	if !ok {
		return false
	}
	return e.code == t.code
}
