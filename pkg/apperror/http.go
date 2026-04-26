package apperror

import "net/http"

// Sentinel errors — use with errors.Is(err, apperror.ErrNotFound), etc.
var (
	ErrBadRequest    = New(http.StatusBadRequest, "bad request")
	ErrUnauthorized  = New(http.StatusUnauthorized, "unauthorized")
	ErrForbidden     = New(http.StatusForbidden, "forbidden")
	ErrNotFound      = New(http.StatusNotFound, "not found")
	ErrConflict      = New(http.StatusConflict, "conflict")
	ErrUnprocessable = New(http.StatusUnprocessableEntity, "unprocessable entity")
	ErrInternal      = New(http.StatusInternalServerError, "internal server error")
)

// Constructors — create a typed error with a custom message.

func BadRequest(message string) AppError {
	return New(http.StatusBadRequest, message)
}

func Unauthorized(message string) AppError {
	return New(http.StatusUnauthorized, message)
}

func Forbidden(message string) AppError {
	return New(http.StatusForbidden, message)
}

func NotFound(message string) AppError {
	return New(http.StatusNotFound, message)
}

func Conflict(message string) AppError {
	return New(http.StatusConflict, message)
}

func Unprocessable(message string) AppError {
	return New(http.StatusUnprocessableEntity, message)
}

func Internal(message string) AppError {
	return New(http.StatusInternalServerError, message)
}

// Checkers — unwrap an error chain and check its type.

func IsNotFound(err error) bool      { return isCode(err, http.StatusNotFound) }
func IsBadRequest(err error) bool    { return isCode(err, http.StatusBadRequest) }
func IsUnauthorized(err error) bool  { return isCode(err, http.StatusUnauthorized) }
func IsForbidden(err error) bool     { return isCode(err, http.StatusForbidden) }
func IsConflict(err error) bool      { return isCode(err, http.StatusConflict) }
func IsUnprocessable(err error) bool { return isCode(err, http.StatusUnprocessableEntity) }
func IsInternal(err error) bool      { return isCode(err, http.StatusInternalServerError) }

func isCode(err error, code int) bool {
	var ae *appError
	for err != nil {
		if e, ok := err.(*appError); ok {
			ae = e
			break
		}
		err = unwrap(err)
	}
	return ae != nil && ae.code == code
}

func unwrap(err error) error {
	type unwrapper interface{ Unwrap() error }
	if u, ok := err.(unwrapper); ok {
		return u.Unwrap()
	}
	return nil
}
