package mapper

import (
	databaseDto "fluxend/internal/api/dto/database"
	databaseDomain "fluxend/internal/domain/database"
)

func ToFunctionResource(function *databaseDomain.Function) databaseDto.FunctionResponse {
	return databaseDto.FunctionResponse{
		Name:       function.Name,
		Type:       function.Type,
		DataType:   function.DataType,
		Definition: function.Definition,
		Language:   function.Language,
	}
}

func ToFunctionResourceCollection(functions []databaseDomain.Function) []databaseDto.FunctionResponse {
	resourceFunctions := make([]databaseDto.FunctionResponse, len(functions))
	for i, function := range functions {
		resourceFunctions[i] = ToFunctionResource(&function)
	}

	return resourceFunctions
}

// ToCronJobResource maps domain cron job to DTO response (minimal).
func ToCronJobResource(cronJob *databaseDomain.CronJob) databaseDto.CronJobResponse {
	return databaseDto.CronJobResponse{
		UUID:       cronJob.UUID.String(),
		Name:       cronJob.Name,
		Schedule:   cronJob.Schedule,
		SQLCommand: cronJob.SQLCommand,
		Enabled:    cronJob.Enabled,
		CreatedAt:  cronJob.CreatedAt,
	}
}

// ToCronJobResourceCollection maps collection (minimal).
func ToCronJobResourceCollection(cronJobs []databaseDomain.CronJob) []databaseDto.CronJobResponse {
	resourceCronJobs := make([]databaseDto.CronJobResponse, len(cronJobs))
	for i, cronJob := range cronJobs {
		resourceCronJobs[i] = ToCronJobResource(&cronJob)
	}

	return resourceCronJobs
}
