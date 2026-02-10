package database

import (
	"fluxend/internal/domain/auth"
	"fluxend/internal/domain/project"
	"fluxend/internal/domain/shared"
	"fluxend/pkg/errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"strings"

	"github.com/robfig/cron/v3"
	"github.com/samber/do"
)

type FunctionService interface {
	List(schema string, projectUUID uuid.UUID, authUser auth.User) ([]Function, error)
	GetByName(name, schema string, projectUUID uuid.UUID, authUser auth.User) (Function, error)
	Create(schema string, request CreateFunctionInput, authUser auth.User) (Function, error)
	Delete(name, schema string, projectUUID uuid.UUID, authUser auth.User) (bool, error)
}

// CronJobService is minimal interface for cron job handlers (add/update/delete spec, parsed to background jobs).
type CronJobService interface {
	List(projectUUID uuid.UUID, authUser auth.User) ([]CronJob, error)
	GetByUUID(cronJobUUID uuid.UUID, authUser auth.User) (CronJob, error)
	Create(request CreateCronJobInput, authUser auth.User) (CronJob, error)
	Update(cronJobUUID uuid.UUID, authUser auth.User, request UpdateCronJobInput) (CronJob, error)
	Delete(cronJobUUID uuid.UUID, authUser auth.User) (bool, error)
}

type FunctionServiceImpl struct {
	connectionService ConnectionService
	projectPolicy     *project.Policy
	databaseRepo      shared.DatabaseService
	projectRepo       project.Repository
}

func NewFunctionService(injector *do.Injector) (FunctionService, error) {
	connectionService := do.MustInvoke[ConnectionService](injector)
	policy := do.MustInvoke[*project.Policy](injector)
	databaseRepo := do.MustInvoke[shared.DatabaseService](injector)
	projectRepo := do.MustInvoke[project.Repository](injector)

	return &FunctionServiceImpl{
		connectionService: connectionService,
		projectPolicy:     policy,
		databaseRepo:      databaseRepo,
		projectRepo:       projectRepo,
	}, nil
}

func (s *FunctionServiceImpl) List(schema string, projectUUID uuid.UUID, authUser auth.User) ([]Function, error) {
	dbName, err := s.projectRepo.GetDatabaseNameByUUID(projectUUID)
	if err != nil {
		return []Function{}, err
	}

	organizationUUID, err := s.projectRepo.GetOrganizationUUIDByProjectUUID(projectUUID)
	if err != nil {
		return []Function{}, err
	}

	if !s.projectPolicy.CanAccess(organizationUUID, authUser) {
		return []Function{}, errors.NewForbiddenError("function.error.listForbidden")
	}

	clientFunctionRepo, connection, err := s.getClientFunctionRepo(dbName)
	if err != nil {
		return []Function{}, err
	}
	defer connection.Close()

	return clientFunctionRepo.List(schema)
}

func (s *FunctionServiceImpl) GetByName(name, schema string, projectUUID uuid.UUID, authUser auth.User) (Function, error) {
	dbName, err := s.projectRepo.GetDatabaseNameByUUID(projectUUID)
	if err != nil {
		return Function{}, err
	}

	organizationUUID, err := s.projectRepo.GetOrganizationUUIDByProjectUUID(projectUUID)
	if err != nil {
		return Function{}, err
	}

	if !s.projectPolicy.CanAccess(organizationUUID, authUser) {
		return Function{}, errors.NewForbiddenError("function.error.listForbidden")
	}

	clientFunctionRepo, connection, err := s.getClientFunctionRepo(dbName)
	if err != nil {
		return Function{}, err
	}
	defer connection.Close()

	return clientFunctionRepo.GetByName(schema, name)
}

func (s *FunctionServiceImpl) Create(schema string, request CreateFunctionInput, authUser auth.User) (Function, error) {
	dbName, err := s.projectRepo.GetDatabaseNameByUUID(request.ProjectUUID)
	if err != nil {
		return Function{}, err
	}

	organizationUUID, err := s.projectRepo.GetOrganizationUUIDByProjectUUID(request.ProjectUUID)
	if err != nil {
		return Function{}, err
	}

	if !s.projectPolicy.CanCreate(organizationUUID, authUser) {
		return Function{}, errors.NewForbiddenError("function.error.listForbidden")
	}

	clientFunctionRepo, connection, err := s.getClientFunctionRepo(dbName)
	if err != nil {
		return Function{}, err
	}
	defer connection.Close()

	definitionQuery, err := s.buildDefinition(schema, request)
	if err != nil {
		return Function{}, err
	}

	if err = clientFunctionRepo.Create(definitionQuery); err != nil {
		return Function{}, err
	}

	return clientFunctionRepo.GetByName(schema, request.Name)
}

func (s *FunctionServiceImpl) Delete(schema, name string, projectUUID uuid.UUID, authUser auth.User) (bool, error) {
	dbName, err := s.projectRepo.GetDatabaseNameByUUID(projectUUID)
	if err != nil {
		return false, err
	}

	organizationUUID, err := s.projectRepo.GetOrganizationUUIDByProjectUUID(projectUUID)
	if err != nil {
		return false, err
	}

	if !s.projectPolicy.CanUpdate(organizationUUID, authUser) {
		return false, errors.NewForbiddenError("function.error.listForbidden")
	}

	clientFunctionRepo, connection, err := s.getClientFunctionRepo(dbName)
	if err != nil {
		return false, err
	}
	defer connection.Close()

	if err = clientFunctionRepo.Delete(schema, name); err != nil {
		return false, err
	}

	return true, nil
}

func (s *FunctionServiceImpl) buildDefinition(schema string, request CreateFunctionInput) (string, error) {
	var params []string
	for _, param := range request.Parameters {
		params = append(params, fmt.Sprintf("%s %s", pq.QuoteIdentifier(param.Name), pq.QuoteIdentifier(param.Type)))
	}
	paramList := strings.Join(params, ", ")

	sql := fmt.Sprintf(
		`CREATE OR REPLACE FUNCTION %s.%s(%s) RETURNS %s AS $$ %s; $$ LANGUAGE %s;`,
		schema,
		pq.QuoteIdentifier(request.Name),
		paramList,
		pq.QuoteIdentifier(request.ReturnType),
		pq.QuoteIdentifier(request.Definition),
		pq.QuoteIdentifier(request.Language),
	)

	return strings.ReplaceAll(sql, ";;", ";"), nil
}

func (s *FunctionServiceImpl) getClientFunctionRepo(dbName string) (FunctionRepository, *sqlx.DB, error) {
	repo, connection, err := s.connectionService.GetFunctionRepo(dbName, nil)
	if err != nil {
		return nil, nil, err
	}

	clientRepo, ok := repo.(FunctionRepository)
	if !ok {
		connection.Close()

		return nil, nil, errors.NewUnprocessableError("clientFunctionRepo is invalid")
	}

	return clientRepo, connection, nil
}

// CronJobServiceImpl handles real cron scheduling via robfig/cron (ticks at exact schedule times).
// In-memory map for jobs; global cron scheduler; logs on each tick (SQL demo).
// No DB/persistence yet.
type CronJobServiceImpl struct {
	mu      sync.RWMutex
	jobs    map[uuid.UUID]CronJob
	cron    *cron.Cron
	entryID map[uuid.UUID]cron.EntryID // for remove on delete/update
}

func NewCronJobService(injector *do.Injector) (CronJobService, error) {
	c := cron.New()
	c.Start() // start scheduler
	return &CronJobServiceImpl{
		jobs:    make(map[uuid.UUID]CronJob),
		cron:    c,
		entryID: make(map[uuid.UUID]cron.EntryID),
	}, nil
}

func (s *CronJobServiceImpl) List(projectUUID uuid.UUID, authUser auth.User) ([]CronJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]CronJob, 0, len(s.jobs))
	for _, job := range s.jobs {
		list = append(list, job)
	}
	return list, nil
}

func (s *CronJobServiceImpl) GetByUUID(cronJobUUID uuid.UUID, authUser auth.User) (CronJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[cronJobUUID]
	if !ok {
		return CronJob{}, errors.NewNotFoundError("cronjob.error.notFound")
	}
	return job, nil
}

func (s *CronJobServiceImpl) Create(request CreateCronJobInput, authUser auth.User) (CronJob, error) {
	id := uuid.New()
	job := CronJob{
		UUID:       id,
		Name:       request.Name,
		Schedule:   request.Schedule,
		SQLCommand: request.SQLCommand,
		Enabled:    request.Enabled,
		CreatedAt:  time.Now().Format(time.RFC3339),
	}

	// Add to cron scheduler (ticks exactly per schedule; logs on fire)
	entryID, err := s.cron.AddFunc(job.Schedule, func() {
		if job.Enabled {
			log.Printf("Cron tick for %s (at %s): executing SQL [%s]", job.Name, time.Now().Format(time.RFC3339), job.SQLCommand)
			// TODO: real SQL exec here in future
		}
	})
	if err != nil {
		return CronJob{}, errors.NewUnprocessableError("invalid cron schedule: " + err.Error())
	}

	s.mu.Lock()
	s.jobs[id] = job
	s.entryID[id] = entryID
	s.mu.Unlock()

	return job, nil
}

func (s *CronJobServiceImpl) Update(cronJobUUID uuid.UUID, authUser auth.User, request UpdateCronJobInput) (CronJob, error) {
	s.mu.Lock()
	job, ok := s.jobs[cronJobUUID]
	if !ok {
		s.mu.Unlock()
		return CronJob{}, errors.NewNotFoundError("cronjob.error.notFound")
	}
	// Remove old cron entry
	if entryID, exists := s.entryID[cronJobUUID]; exists {
		s.cron.Remove(entryID)
	}
	// Update fields
	job.Name = request.Name
	job.Schedule = request.Schedule
	job.SQLCommand = request.SQLCommand
	job.Enabled = request.Enabled
	s.jobs[cronJobUUID] = job

	// Re-add to cron (new schedule; ticks exactly per cron spec)
	entryID, err := s.cron.AddFunc(job.Schedule, func() {
		if job.Enabled {
			log.Printf("Cron tick for %s (at %s): executing SQL [%s]", job.Name, time.Now().Format(time.RFC3339), job.SQLCommand)
			// TODO: real SQL exec here in future
		}
	})
	if err != nil {
		s.mu.Unlock()
		return CronJob{}, errors.NewUnprocessableError("invalid cron schedule: " + err.Error())
	}
	s.entryID[cronJobUUID] = entryID
	s.mu.Unlock()

	return job, nil
}

func (s *CronJobServiceImpl) Delete(cronJobUUID uuid.UUID, authUser auth.User) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Remove from cron scheduler
	if entryID, exists := s.entryID[cronJobUUID]; exists {
		s.cron.Remove(entryID)
		delete(s.entryID, cronJobUUID)
	}
	delete(s.jobs, cronJobUUID)
	return true, nil
}
