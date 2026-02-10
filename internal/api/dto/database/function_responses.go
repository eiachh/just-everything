package database

type FunctionResponse struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	DataType   string `json:"dataType"`
	Definition string `json:"definition"`
	Language   string `json:"language"`
}

// CronJobResponse is minimal response for cron job (includes spec for SQL command).
type CronJobResponse struct {
	UUID       string `json:"uuid"`
	Name       string `json:"name"`
	Schedule   string `json:"schedule"`
	SQLCommand string `json:"sql_command"`
	Enabled    bool   `json:"enabled"`
	CreatedAt  string `json:"created_at"`
}

