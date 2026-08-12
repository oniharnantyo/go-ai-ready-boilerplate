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

// ListTasksSuite tests the ListTasks use case.
type ListTasksSuite struct {
	suite.Suite

	mockRepo *reposmocks.MockTaskRepository
	usecase  driver.TaskLister

	ctx context.Context
	now time.Time
}

func (s *ListTasksSuite) SetupTest() {
	s.mockRepo = reposmocks.NewMockTaskRepository(s.T())
	s.usecase = NewListTasksUsecase(s.mockRepo)

	s.ctx = context.Background()
	s.now = time.Now()
}

func (s *ListTasksSuite) makeTask(id, title string, status domain.Status) domain.Task {
	t, err := domain.New(domain.ID(id), title, "description", nil, s.now)
	s.Require().NoError(err)
	if status != domain.StatusTodo {
		_ = t.ChangeStatus(status, s.now)
	}
	return t
}

func (s *ListTasksSuite) TestListTasks_AllTasks() {
	expectedTasks := []domain.Task{
		s.makeTask("task-1", "task 1", domain.StatusTodo),
		s.makeTask("task-2", "task 2", domain.StatusInProgress),
	}

	s.mockRepo.EXPECT().List(s.ctx, domain.Status("")).Return(expectedTasks, nil)

	result, err := s.usecase.ListTasks(s.ctx, domain.Status(""))

	s.NoError(err)
	s.Len(result, 2)
}

func (s *ListTasksSuite) TestListTasks_ByStatus() {
	expectedTasks := []domain.Task{
		s.makeTask("task-1", "todo task", domain.StatusTodo),
		s.makeTask("task-2", "another todo", domain.StatusTodo),
	}

	s.mockRepo.EXPECT().List(s.ctx, domain.StatusTodo).Return(expectedTasks, nil)

	result, err := s.usecase.ListTasks(s.ctx, domain.StatusTodo)

	s.NoError(err)
	s.Len(result, 2)
	for _, task := range result {
		s.Equal(domain.StatusTodo, task.Status)
	}
}

func (s *ListTasksSuite) TestListTasks_EmptyResult() {
	s.mockRepo.EXPECT().List(s.ctx, domain.StatusTodo).Return([]domain.Task{}, nil)

	result, err := s.usecase.ListTasks(s.ctx, domain.StatusTodo)

	s.NoError(err)
	s.Empty(result)
}

func (s *ListTasksSuite) TestListTasks_RepositoryError() {
	repoErr := errors.New("database failed")

	s.mockRepo.EXPECT().List(s.ctx, mock.AnythingOfType("domain.Status")).Return([]domain.Task{}, repoErr)

	result, err := s.usecase.ListTasks(s.ctx, domain.StatusTodo)

	s.Error(err)
	s.ErrorIs(err, repoErr)
	s.Empty(result)
}

func TestListTasksSuite(t *testing.T) {
	suite.Run(t, new(ListTasksSuite))
}
