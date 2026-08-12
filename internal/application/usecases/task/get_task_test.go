package task

import (
	"context"
	"errors"
	"testing"
	"time"

	reposmocks "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories/mocks"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
	"github.com/stretchr/testify/suite"
)

type GetTaskSuite struct {
	suite.Suite
	mockRepo  *reposmocks.MockTaskRepository
	mockCache *reposmocks.MockTaskCache
	usecase   driver.TaskGetter
	ctx       context.Context
	taskID    domain.ID
	now       time.Time
}

func (s *GetTaskSuite) SetupTest() {
	s.mockRepo = reposmocks.NewMockTaskRepository(s.T())
	s.mockCache = reposmocks.NewMockTaskCache(s.T())
	s.usecase = NewGetTaskUsecase(s.mockRepo, s.mockCache)
	s.ctx = context.Background()
	s.taskID = "task-id-1"
	s.now = time.Now()
}

func (s *GetTaskSuite) makeTask(title string) domain.Task {
	t, err := domain.New(s.taskID, title, "description", nil, s.now)
	s.Require().NoError(err)
	return t
}

func (s *GetTaskSuite) TestGetTask_CacheHit() {
	expectedTask := s.makeTask("cached task")
	s.mockCache.EXPECT().Get(s.ctx, s.taskID).Return(expectedTask, true)
	result, err := s.usecase.GetTask(s.ctx, s.taskID)
	s.NoError(err)
	s.Equal(expectedTask.ID, result.ID)
}

func (s *GetTaskSuite) TestGetTask_CacheMiss_RepositoryHit() {
	expectedTask := s.makeTask("db task")
	s.mockCache.EXPECT().Get(s.ctx, s.taskID).Return(domain.Task{}, false)
	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(expectedTask, nil)
	s.mockCache.EXPECT().Set(s.ctx, expectedTask).Return()
	result, err := s.usecase.GetTask(s.ctx, s.taskID)
	s.NoError(err)
	s.Equal(expectedTask.ID, result.ID)
}

func (s *GetTaskSuite) TestGetTask_NotFound() {
	s.mockCache.EXPECT().Get(s.ctx, s.taskID).Return(domain.Task{}, false)
	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(domain.Task{}, domain.ErrNotFound)
	_, err := s.usecase.GetTask(s.ctx, s.taskID)
	s.Error(err)
	s.ErrorIs(err, domain.ErrNotFound)
}

func (s *GetTaskSuite) TestGetTask_RepositoryError() {
	repoErr := errors.New("database failed")
	s.mockCache.EXPECT().Get(s.ctx, s.taskID).Return(domain.Task{}, false)
	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(domain.Task{}, repoErr)
	_, err := s.usecase.GetTask(s.ctx, s.taskID)
	s.Error(err)
	s.ErrorIs(err, repoErr)
}

func TestGetTaskSuite(t *testing.T) {
	suite.Run(t, new(GetTaskSuite))
}
