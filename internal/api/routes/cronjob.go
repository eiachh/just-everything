package routes

import (
	"fluxend/internal/api/handlers"
	"github.com/labstack/echo/v4"
	"github.com/samber/do"
)

// RegisterCronJobRoutes registers the cron-jobs endpoints (minimal, auth only).
func RegisterCronJobRoutes(e *echo.Echo, container *do.Injector, authMiddleware echo.MiddlewareFunc) {
	cronJobController := do.MustInvoke[*handlers.CronJobHandler](container)

	cronJobsGroup := e.Group("cron-jobs", authMiddleware)

	cronJobsGroup.GET("", cronJobController.List)
	cronJobsGroup.POST("", cronJobController.Store)
	cronJobsGroup.GET("/:cronJobUUID", cronJobController.Show)
	cronJobsGroup.PUT("/:cronJobUUID", cronJobController.Update)
	cronJobsGroup.DELETE("/:cronJobUUID", cronJobController.Delete)
}
