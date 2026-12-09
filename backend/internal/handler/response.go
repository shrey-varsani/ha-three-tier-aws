package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/ha-three-tier-aws/backend/internal/apperror"
	"github.com/ha-three-tier-aws/backend/internal/middleware"
)

// SuccessResponse is the standard JSON envelope for successful API responses.
type SuccessResponse struct {
	Data       any    `json:"data"`
	RequestID  string `json:"request_id,omitempty"`
	InstanceID string `json:"instance_id,omitempty"`
}

// ErrorResponse is the standard JSON envelope for failed API responses.
type ErrorResponse struct {
	Error      *apperror.AppError `json:"error"`
	RequestID  string             `json:"request_id,omitempty"`
	InstanceID string             `json:"instance_id,omitempty"`
}

func respondSuccess(c *gin.Context, status int, instanceID string, data any) {
	c.JSON(status, SuccessResponse{
		Data:       data,
		RequestID:  middleware.GetRequestID(c),
		InstanceID: instanceID,
	})
}

func respondError(c *gin.Context, logger *slog.Logger, instanceID string, err error) {
	appErr := apperror.FromError(err)

	if appErr.StatusCode >= http.StatusInternalServerError && logger != nil {
		logger.Error("request failed with internal error",
			slog.String("instance_id", instanceID),
			slog.String("request_id", middleware.GetRequestID(c)),
			slog.String("code", appErr.Code),
			slog.Any("error", err),
		)
	}

	c.JSON(appErr.StatusCode, ErrorResponse{
		Error:      appErr,
		RequestID:  middleware.GetRequestID(c),
		InstanceID: instanceID,
	})
}

func bindJSON(c *gin.Context, dst any) error {
	if err := c.ShouldBindJSON(dst); err != nil {
		var valErrs validator.ValidationErrors
		if errors.As(err, &valErrs) {
			details := make(map[string]string, len(valErrs))
			for _, fe := range valErrs {
				details[fe.Field()] = formatValidationError(fe)
			}
			return apperror.BadRequest("validation failed", details)
		}
		return apperror.BadRequest("invalid JSON request body", err.Error())
	}
	return nil
}

func formatValidationError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "min":
		return fmt.Sprintf("must be at least %s characters", fe.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", fe.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fe.Param())
	default:
		return fmt.Sprintf("failed %s validation", fe.Tag())
	}
}
