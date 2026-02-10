package handlers

import (
	"fluxend/internal/api/dto"
	databaseDto "fluxend/internal/api/dto/database"
	"fluxend/internal/api/mapper"
	"fluxend/internal/api/response"
	"fluxend/internal/domain/database"
	"fluxend/pkg/auth"
	"github.com/labstack/echo/v4"
	"github.com/samber/do"
)

type CronJobHandler struct {
	cronJobService database.CronJobService
}

func NewCronJobHandler(injector *do.Injector) (*CronJobHandler, error) {
	cronJobService := do.MustInvoke[database.CronJobService](injector)

	return &CronJobHandler{cronJobService: cronJobService}, nil
}

// List retrieves all cron jobs for a project
//
// @Summary List cron jobs
// @Description Retrieve a list of all cron jobs for the specified project
// @Tags Cron Jobs
//
// @Accept json
// @Produce json
//
// @Param Authorization header string true "Bearer Token"
// @Param X-Project header string true "Project UUID"
//
// @Success 200 {array} response.Response{content=[]database.CronJobResponse} "List of cron jobs"
// @Failure 401 {object} response.UnauthorizedErrorResponse "Unauthorized response"
// @Failure 500 {object} response.InternalServerErrorResponse "Internal server error response"
//
// @Router /cron-jobs [get]
func (ch *CronJobHandler) List(c echo.Context) error {
	var request dto.DefaultRequestWithProjectHeader
	if err := request.BindAndValidate(c); err != nil {
		return response.UnprocessableResponse(c, err)
	}
	authUser, _ := auth.NewAuth(c).User()

	cronJobs, err := ch.cronJobService.List(request.ProjectUUID, authUser)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	return response.SuccessResponse(c, mapper.ToCronJobResourceCollection(cronJobs))
}

// Show retrieves details of a specific cron job
//
// @Summary Retrieve cron job
// @Description Get details of a specific cron job
// @Tags Cron Jobs
//
// @Accept json
// @Produce json
//
// @Param Authorization header string true "Bearer Token"
// @Param X-Project header string true "Project UUID"
//
// @Param cronJobUUID path string true "Cron Job UUID"
//
// @Success 200 {object} response.Response{content=database.CronJobResponse} "Cron job details"
// @Failure 400 {object} response.BadRequestErrorResponse "Bad request response"
// @Failure 401 {object} response.UnauthorizedErrorResponse "Unauthorized response"
// @Failure 500 {object} response.InternalServerErrorResponse "Internal server error response"
//
// @Router /cron-jobs/{cronJobUUID} [get]
func (ch *CronJobHandler) Show(c echo.Context) error {
	var request dto.DefaultRequestWithProjectHeader
	if err := request.BindAndValidate(c); err != nil {
		return response.UnprocessableResponse(c, err)
	}

	authUser, _ := auth.NewAuth(c).User()

	cronJobUUID, err := request.GetUUIDPathParam(c, "cronJobUUID", true)
	if err != nil {
		return response.BadRequestResponse(c, err.Error())
	}

	fetchedCronJob, err := ch.cronJobService.GetByUUID(cronJobUUID, authUser)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	return response.SuccessResponse(c, mapper.ToCronJobResource(&fetchedCronJob))
}

// Store creates a new cron job
//
// @Summary Create cron job
// @Description Add a new cron job spec which will be parsed into a scheduled job
// @Tags Cron Jobs
//
// @Accept json
// @Produce json
//
// @Param Authorization header string true "Bearer Token"
// @Param X-Project header string true "Project UUID"
//
// @Param cronjob body database.CreateCronJobRequest true "Cron job details including schedule and SQL command"
//
// @Success 201 {object} response.Response{content=database.CronJobResponse} "Cron job created"
// @Failure 422 {object} response.UnprocessableErrorResponse "Unprocessable input response"
// @Failure 400 {object} response.BadRequestErrorResponse "Bad request response"
// @Failure 401 {object} response.UnauthorizedErrorResponse "Unauthorized response"
// @Failure 500 {object} response.InternalServerErrorResponse "Internal server error response"
//
// @Router /cron-jobs [post]
func (ch *CronJobHandler) Store(c echo.Context) error {
	var request databaseDto.CreateCronJobRequest
	if err := request.BindAndValidate(c); err != nil {
		return response.UnprocessableResponse(c, err)
	}

	authUser, _ := auth.NewAuth(c).User()

	createdCronJob, err := ch.cronJobService.Create(databaseDto.ToCreateCronJobInput(request), authUser)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	return response.CreatedResponse(c, mapper.ToCronJobResource(&createdCronJob))
}

// Update updates an existing cron job spec
//
// @Summary Update cron job
// @Description Update a cron job spec (schedule, SQL, etc.) and reschedule the job
// @Tags Cron Jobs
//
// @Accept json
// @Produce json
//
// @Param Authorization header string true "Bearer Token"
// @Param X-Project header string true "Project UUID"
//
// @Param cronJobUUID path string true "Cron Job UUID"
// @Param cronjob body database.UpdateCronJobRequest true "Updated cron job details"
//
// @Success 200 {object} response.Response{content=database.CronJobResponse} "Cron job updated"
// @Failure 422 {object} response.UnprocessableErrorResponse "Unprocessable input response"
// @Failure 400 {object} response.BadRequestErrorResponse "Bad request response"
// @Failure 401 {object} response.UnauthorizedErrorResponse "Unauthorized response"
// @Failure 500 {object} response.InternalServerErrorResponse "Internal server error response"
//
// @Router /cron-jobs/{cronJobUUID} [put]
func (ch *CronJobHandler) Update(c echo.Context) error {
	var request databaseDto.UpdateCronJobRequest
	if err := request.BindAndValidate(c); err != nil {
		return response.UnprocessableResponse(c, err)
	}

	authUser, _ := auth.NewAuth(c).User()

	cronJobUUID, err := request.GetUUIDPathParam(c, "cronJobUUID", true)
	if err != nil {
		return response.BadRequestResponse(c, err.Error())
	}

	updatedCronJob, err := ch.cronJobService.Update(cronJobUUID, authUser, databaseDto.ToUpdateCronJobInput(request))
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	return response.SuccessResponse(c, mapper.ToCronJobResource(&updatedCronJob))
}

// Delete removes a cron job
//
// @Summary Delete cron job
// @Description Remove a cron job spec and stop the scheduled job
// @Tags Cron Jobs
//
// @Accept json
// @Produce json
//
// @Param Authorization header string true "Bearer Token"
// @Param X-Project header string true "Project UUID"
//
// @Param cronJobUUID path string true "Cron Job UUID"
//
// @Success 204 "Cron job deleted"
// @Failure 400 {object} response.BadRequestErrorResponse "Bad request response"
// @Failure 401 {object} response.UnauthorizedErrorResponse "Unauthorized response"
// @Failure 500 {object} response.InternalServerErrorResponse "Internal server error response"
//
// @Router /cron-jobs/{cronJobUUID} [delete]
func (ch *CronJobHandler) Delete(c echo.Context) error {
	var request dto.DefaultRequestWithProjectHeader
	if err := request.BindAndValidate(c); err != nil {
		return response.UnprocessableResponse(c, err)
	}

	authUser, _ := auth.NewAuth(c).User()

	cronJobUUID, err := request.GetUUIDPathParam(c, "cronJobUUID", true)
	if err != nil {
		return response.BadRequestResponse(c, err.Error())
	}

	if _, err := ch.cronJobService.Delete(cronJobUUID, authUser); err != nil {
		return response.ErrorResponse(c, err)
	}

	return response.DeletedResponse(c, nil)
}
