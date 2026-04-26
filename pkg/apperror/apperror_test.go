package apperror_test

import (
	"errors"
	"net/http"
	"testing"

	"ecox/pkg/apperror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	err := apperror.New(http.StatusNotFound, "not found")
	require.NotNil(t, err)
	assert.Equal(t, http.StatusNotFound, err.Code())
	assert.Equal(t, "not found", err.Message())
	assert.Equal(t, "not found", err.Error())
	assert.Nil(t, err.Unwrap())
}

func TestWrap(t *testing.T) {
	cause := errors.New("db error")
	err := apperror.Wrap(cause, http.StatusInternalServerError, "internal error")
	require.NotNil(t, err)
	assert.Equal(t, http.StatusInternalServerError, err.Code())
	assert.Equal(t, cause, err.Unwrap())
}

func TestIs_SameCode(t *testing.T) {
	err := apperror.NotFound("something not found")
	assert.True(t, errors.Is(err, apperror.ErrNotFound))
}

func TestIs_DifferentCode(t *testing.T) {
	err := apperror.NotFound("something not found")
	assert.False(t, errors.Is(err, apperror.ErrBadRequest))
}

func TestIs_NonAppError(t *testing.T) {
	err := errors.New("plain error")
	assert.False(t, errors.Is(err, apperror.ErrNotFound))
}

func TestHTTPConstructors(t *testing.T) {
	cases := []struct {
		err  apperror.AppError
		code int
	}{
		{apperror.BadRequest("x"), http.StatusBadRequest},
		{apperror.Unauthorized("x"), http.StatusUnauthorized},
		{apperror.Forbidden("x"), http.StatusForbidden},
		{apperror.NotFound("x"), http.StatusNotFound},
		{apperror.Conflict("x"), http.StatusConflict},
		{apperror.Unprocessable("x"), http.StatusUnprocessableEntity},
		{apperror.Internal("x"), http.StatusInternalServerError},
	}
	for _, c := range cases {
		assert.Equal(t, c.code, c.err.Code())
	}
}

func TestCheckers(t *testing.T) {
	assert.True(t, apperror.IsNotFound(apperror.NotFound("x")))
	assert.False(t, apperror.IsNotFound(apperror.Internal("x")))

	assert.True(t, apperror.IsBadRequest(apperror.BadRequest("x")))
	assert.True(t, apperror.IsInternal(apperror.Internal("x")))
	assert.True(t, apperror.IsUnauthorized(apperror.Unauthorized("x")))
	assert.True(t, apperror.IsForbidden(apperror.Forbidden("x")))
	assert.True(t, apperror.IsConflict(apperror.Conflict("x")))
	assert.True(t, apperror.IsUnprocessable(apperror.Unprocessable("x")))
}

func TestCheckers_WrappedError(t *testing.T) {
	cause := errors.New("original")
	wrapped := apperror.Wrap(cause, http.StatusNotFound, "not found")
	assert.True(t, apperror.IsNotFound(wrapped))
}
