package response

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"edumatch/backend/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ErrorBody struct {
	Error string `json:"error"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, data)
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func Error(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	message := "internal server error"

	switch {
	case errors.Is(err, domain.ErrTelegramNotConfigured):
		status = http.StatusServiceUnavailable
		message = err.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		message = err.Error()
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		message = err.Error()
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		message = err.Error()
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusConflict
		message = err.Error()
	case errors.Is(err, domain.ErrValidation):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, domain.ErrInvalidCredentials):
		status = http.StatusUnauthorized
		message = err.Error()
	default:
		var syntaxError *json.SyntaxError
		var typeError *json.UnmarshalTypeError
		var validationErrors validator.ValidationErrors
		if errors.Is(err, io.EOF) || errors.As(err, &syntaxError) || errors.As(err, &typeError) || errors.As(err, &validationErrors) {
			status = http.StatusBadRequest
			message = "invalid request body"
		}
	}

	c.JSON(status, ErrorBody{Error: message})
}
