package task

import (
	"context"
	"errors"
	"testing"
	"time"

	reposmocks "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories/mocks"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

// ChangeTaskStatusSuite tests the ChangeTaskStatus use case.
type ChangeTaskStatusSuite struct {
	suite.Suite

	mockRepo  *reposmocks.MockTaskRepository
	mockCache *reposmocks.MockTaskCache
	usecase   driver.TaskStatusChanger

	ctx    context.Context
	taskID domain.ID
	now    time.Time
}

func (s *ChangeTaskStatusSuite) SetupTest() {
	s.mockRepo = reposmocks.NewMockTaskRepository(s.T())
	s.mockCache = reposmocks.NewMockTaskCache(s.T())

	s.usecase = NewChangeTaskStatusUsecase(s.mockRepo, s.mockCache)

	s.ctx = context.Background()
	s.taskID = "task-id-1"
	s.now = time.Now()
}

func (s *ChangeTaskStatusSuite) makeTask(title string) domain.Task {
	t, err := domain.New(s.taskID, title, "description", nil, s.now)
	s.Require().NoError(err)
	return t
}

func (s *ChangeTaskStatusSuite) TestChangeStatus_ValidTransition() {
	existingTask := s.makeTask("task")

	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(existingTask, nil)
	s.mockRepo.EXPECT().Update(s.ctx, mock.MatchedBy(func(t domain.Task) bool {
		return t.Status == domain.StatusInProgress
	})).Return(nil)
	s.mockCache.EXPECT().Delete(s.ctx, s.taskID).Return()

	result, err := s.usecase.ChangeTaskStatus(s.ctx, s.taskID, domain.StatusInProgress)

	s.NoError(err)
	s.Equal(domain.StatusInProgress, result.Status)
}

func (s *ChangeTaskStatusSuite) TestChangeStatus_NotFound() {
	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(domain.Task{}, domain.ErrNotFound)

	result, err := s.usecase.ChangeTaskStatus(s.ctx, s.taskID, domain.StatusInProgress)

	s.Error(err)
	s.ErrorIs(err, domain.ErrNotFound)
	s.Empty(result.ID)
}

func (s *ChangeTaskStatusSuite) TestChangeStatus_InvalidTransition() {
	existingTask := s.makeTask("task")
	_ = existingTask.ChangeStatus(domain.StatusDone, s.now)

	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(existingTask, nil)

	result, err := s.usecase.ChangeTaskStatus(s.ctx, s.taskID, domain.StatusInProgress)

	s.Error(err)
	s.Empty(result.ID)
}

func (s *ChangeTaskStatusSuite) TestChangeStatus_RepositoryError() {
	existingTask := s.makeTask("task")
	repoErr := errors.New("database failed")

	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(existingTask, nil)
	s.mockRepo.EXPECT().Update(s.ctx, mock.AnythingOfType("domain.Task")).Return(repoErr)

	result, err := s.usecase.ChangeTaskStatus(s.ctx, s.taskID, domain.StatusInProgress)

	s.Error(err)
	s.ErrorIs(err, repoErr)
	s.Empty(result.ID)
}

func TestChangeTaskStatusSuite(t *testing.T) {
	suite.Run(t, new(ChangeTaskStatusSuite))
}
