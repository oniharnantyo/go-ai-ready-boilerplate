package task

import (
	"context"
	"errors"
	"testing"

	reposmocks "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories/mocks"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
	"github.com/stretchr/testify/suite"
)

// DeleteTaskSuite tests the DeleteTask use case.
type DeleteTaskSuite struct {
	suite.Suite

	mockRepo  *reposmocks.MockTaskRepository
	mockCache *reposmocks.MockTaskCache
	usecase   driver.TaskDeleter

	ctx    context.Context
	taskID domain.ID
}

func (s *DeleteTaskSuite) SetupTest() {
	s.mockRepo = reposmocks.NewMockTaskRepository(s.T())
	s.mockCache = reposmocks.NewMockTaskCache(s.T())

	s.usecase = NewDeleteTaskUsecase(s.mockRepo, s.mockCache)

	s.ctx = context.Background()
	s.taskID = "task-id-1"
}

func (s *DeleteTaskSuite) TestDeleteTask_Success() {
	s.mockRepo.EXPECT().Delete(s.ctx, s.taskID).Return(nil)
	s.mockCache.EXPECT().Delete(s.ctx, s.taskID).Return()

	err := s.usecase.DeleteTask(s.ctx, s.taskID)

	s.NoError(err)
}

func (s *DeleteTaskSuite) TestDeleteTask_NotFound() {
	s.mockRepo.EXPECT().Delete(s.ctx, s.taskID).Return(domain.ErrNotFound)

	err := s.usecase.DeleteTask(s.ctx, s.taskID)

	// Current implementation returns error on not found
	s.Error(err)
	s.ErrorIs(err, domain.ErrNotFound)
}

func (s *DeleteTaskSuite) TestDeleteTask_RepositoryError() {
	repoErr := errors.New("database failed")

	s.mockRepo.EXPECT().Delete(s.ctx, s.taskID).Return(repoErr)

	err := s.usecase.DeleteTask(s.ctx, s.taskID)

	s.Error(err)
	s.ErrorIs(err, repoErr)
}

func TestDeleteTaskSuite(t *testing.T) {
	suite.Run(t, new(DeleteTaskSuite))
}
