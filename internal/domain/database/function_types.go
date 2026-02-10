package database

import (
	"github.com/google/uuid"
)

type FunctionParameter struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type CreateFunctionInput struct {
	ProjectUUID uuid.UUID           `json:"projectUUID,omitempty"`
	Name        string              `json:"name"`
	Parameters  []FunctionParameter `json:"parameters"`
	Definition  string              `json:"definition"`
	Language    string              `json:"language"`
	ReturnType  string              `json:"return_type"`
}

// CreateCronJobInput is minimal input for creating cron job spec (SQL capable).
type CreateCronJobInput struct {
	ProjectUUID uuid.UUID `json:"projectUUID,omitempty"`
	Name        string    `json:"name"`
	Schedule    string    `json:"schedule"`
	SQLCommand  string    `json:"sql_command"`
	Enabled     bool      `json:"enabled"`
}

// UpdateCronJobInput for updating cron job.
type UpdateCronJobInput struct {
	Name       string `json:"name"`
	Schedule   string `json:"schedule"`
	SQLCommand string `json:"sql_command"`
	Enabled    bool   `json:"enabled"`
}

// CronJob is minimal domain entity for cron job (parsed to scheduled job).
type CronJob struct {
	UUID       uuid.UUID `json:"uuid"`
	Name       string    `json:"name"`
	Schedule   string    `json:"schedule"`
	SQLCommand string    `json:"sql_command"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  string    `json:"created_at"` // placeholder for time
}
