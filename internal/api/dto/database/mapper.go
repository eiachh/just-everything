package database

import (
	"fluxend/internal/domain/database"
)

func ToCreateIndexInput(request CreateIndexRequest) database.CreateIndexInput {
	return database.CreateIndexInput{
		ProjectUUID: request.ProjectUUID,
		Name:        request.Name,
		Columns:     request.Columns,
		IsUnique:    request.IsUnique,
	}
}

func ToCreateColumnInput(request CreateColumnRequest) database.CreateColumnInput {
	return database.CreateColumnInput{
		ProjectUUID: request.ProjectUUID,
		Columns:     request.Columns,
	}
}

func ToRenameColumnInput(request RenameColumnRequest) database.RenameColumnInput {
	return database.RenameColumnInput{
		ProjectUUID: request.ProjectUUID,
		Name:        request.Name,
	}
}

func ToCreateTableInput(request CreateTableRequest) database.CreateTableInput {
	return database.CreateTableInput{
		ProjectUUID: request.ProjectUUID,
		Name:        request.Name,
		Columns:     request.Columns,
	}
}

func ToRenameTableInput(request RenameTableRequest) database.RenameTableInput {
	return database.RenameTableInput{
		ProjectUUID: request.ProjectUUID,
		Name:        request.Name,
	}
}

func ToUploadTableInput(request UploadTableRequest) database.UploadTableInput {
	return database.UploadTableInput{
		ProjectUUID: request.ProjectUUID,
		Name:        request.Name,
		File:        request.File,
	}
}

func ToCreateFunctionInput(request CreateFunctionRequest) database.CreateFunctionInput {
	parameters := make([]database.FunctionParameter, len(request.Parameters))
	for i, param := range request.Parameters {
		parameters[i] = database.FunctionParameter{
			Name: param.Name,
			Type: param.Type,
		}
	}

	return database.CreateFunctionInput{
		ProjectUUID: request.ProjectUUID,
		Parameters:  parameters,
		Name:        request.Name,
		Definition:  request.Definition,
		Language:    request.Language,
		ReturnType:  request.ReturnType,
	}
}

// ToCreateCronJobInput maps DTO to domain input (minimal for cron job spec with SQL).
func ToCreateCronJobInput(request CreateCronJobRequest) database.CreateCronJobInput {
	return database.CreateCronJobInput{
		ProjectUUID: request.ProjectUUID,
		Name:        request.Name,
		Schedule:    request.Schedule,
		SQLCommand:  request.SQLCommand,
		Enabled:     request.Enabled,
	}
}

// ToUpdateCronJobInput maps DTO to domain input for updates.
func ToUpdateCronJobInput(request UpdateCronJobRequest) database.UpdateCronJobInput {
	return database.UpdateCronJobInput{
		Name:       request.Name,
		Schedule:   request.Schedule,
		SQLCommand: request.SQLCommand,
		Enabled:    request.Enabled,
	}
}
