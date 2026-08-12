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

// UpdateTaskSuite tests the UpdateTask use case.
type UpdateTaskSuite struct {
	suite.Suite

	mockRepo  *reposmocks.MockTaskRepository
	mockCache *reposmocks.MockTaskCache
	usecase   driver.TaskUpdater

	ctx    context.Context
	taskID domain.ID
	now    time.Time
}

func (s *UpdateTaskSuite) SetupTest() {
	s.mockRepo = reposmocks.NewMockTaskRepository(s.T())
	s.mockCache = reposmocks.NewMockTaskCache(s.T())

	s.usecase = NewUpdateTaskUsecase(s.mockRepo, s.mockCache)

	s.ctx = context.Background()
	s.taskID = "task-id-1"
	s.now = time.Now()
}

func (s *UpdateTaskSuite) makeTask(title string) domain.Task {
	t, err := domain.New(s.taskID, title, "description", nil, s.now)
	s.Require().NoError(err)
	return t
}

func (s *UpdateTaskSuite) TestUpdateTask_Success() {
	existingTask := s.makeTask("old title")
	newTitle := "new title"
	input := driver.UpdateTaskInput{Title: &newTitle}

	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(existingTask, nil)
	s.mockRepo.EXPECT().Update(s.ctx, mock.MatchedBy(func(t domain.Task) bool {
		return t.ID == s.taskID && t.Title == newTitle
	})).Return(nil)
	s.mockCache.EXPECT().Delete(s.ctx, s.taskID).Return()

	result, err := s.usecase.UpdateTask(s.ctx, s.taskID, input)

	s.NoError(err)
	s.Equal(newTitle, result.Title)
	s.Equal(existingTask.Description, result.Description)
}

func (s *UpdateTaskSuite) TestUpdateTask_NotFound() {
	newTitle := "new title"
	input := driver.UpdateTaskInput{Title: &newTitle}

	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(domain.Task{}, domain.ErrNotFound)

	result, err := s.usecase.UpdateTask(s.ctx, s.taskID, input)

	s.Error(err)
	s.ErrorIs(err, domain.ErrNotFound)
	s.Empty(result.ID)
}

func (s *UpdateTaskSuite) TestUpdateTask_RepositoryError() {
	existingTask := s.makeTask("old title")
	repoErr := errors.New("database failed")
	newTitle := "new title"
	input := driver.UpdateTaskInput{Title: &newTitle}

	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(existingTask, nil)
	s.mockRepo.EXPECT().Update(s.ctx, mock.AnythingOfType("domain.Task")).Return(repoErr)

	result, err := s.usecase.UpdateTask(s.ctx, s.taskID, input)

	s.Error(err)
	s.ErrorIs(err, repoErr)
	s.Empty(result.ID)
}

func (s *UpdateTaskSuite) TestUpdateTask_ValidationError() {
	existingTask := s.makeTask("old title")
	emptyTitle := ""
	input := driver.UpdateTaskInput{Title: &emptyTitle}

	s.mockRepo.EXPECT().GetByID(s.ctx, s.taskID).Return(existingTask, nil)

	result, err := s.usecase.UpdateTask(s.ctx, s.taskID, input)

	s.Error(err)
	s.ErrorIs(err, domain.ErrTitleEmpty)
	s.Empty(result.ID)
}

func TestUpdateTaskSuite(t *testing.T) {
	suite.Run(t, new(UpdateTaskSuite))
}
