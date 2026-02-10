package database

import (
	"fluxend/internal/api/dto"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/labstack/echo/v4"
)

// CreateCronJobRequest represents the request to create a cron job spec (handles SQL commands).
type CreateCronJobRequest struct {
	dto.DefaultRequestWithProjectHeader
	Name       string `json:"name"`
	Schedule   string `json:"schedule"`   // e.g., cron expression
	SQLCommand string `json:"sql_command"`
	Enabled    bool   `json:"enabled"`
}

// UpdateCronJobRequest represents the request to update a cron job spec.
type UpdateCronJobRequest struct {
	dto.DefaultRequestWithProjectHeader
	Name       string `json:"name"`
	Schedule   string `json:"schedule"`
	SQLCommand string `json:"sql_command"`
	Enabled    bool   `json:"enabled"`
}

func (r *CreateCronJobRequest) BindAndValidate(c echo.Context) []string {
	if err := c.Bind(r); err != nil {
		return []string{"Invalid request payload"}
	}

	if err := r.WithProjectHeader(c); err != nil {
		return []string{err.Error()}
	}

	err := validation.ValidateStruct(r,
		validation.Field(&r.Name, validation.Required.Error("name is required"), validation.Length(1, 255)),
		validation.Field(&r.Schedule, validation.Required.Error("schedule is required")),
		validation.Field(&r.SQLCommand, validation.Required.Error("sql_command is required")),
	)
	if err != nil {
		return r.ExtractValidationErrors(err)
	}
	return nil
}

func (r *UpdateCronJobRequest) BindAndValidate(c echo.Context) []string {
	if err := c.Bind(r); err != nil {
		return []string{"Invalid request payload"}
	}

	if err := r.WithProjectHeader(c); err != nil {
		return []string{err.Error()}
	}

	// Minimal validation for update
	err := validation.ValidateStruct(r,
		validation.Field(&r.Name, validation.Required.Error("name is required")),
	)
	if err != nil {
		return r.ExtractValidationErrors(err)
	}
	return nil
}
