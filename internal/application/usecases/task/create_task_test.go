package task

import (
	"context"
	"errors"
	"testing"

	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/events/mocks"
	reposmocks "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories/mocks"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

// CreateTaskSuite tests the CreateTask use case.
type CreateTaskSuite struct {
	suite.Suite

	mockRepo      *reposmocks.MockTaskRepository
	mockPublisher *mocks.MockTaskEventPublisher
	usecase       driver.TaskCreator

	ctx    context.Context
	taskID domain.ID
}

func (s *CreateTaskSuite) SetupTest() {
	s.mockRepo = reposmocks.NewMockTaskRepository(s.T())
	s.mockPublisher = mocks.NewMockTaskEventPublisher(s.T())

	newID := func() domain.ID { return "task-id-1" }
	s.usecase = NewCreateTaskUsecase(s.mockRepo, s.mockPublisher, newID)

	s.ctx = context.Background()
	s.taskID = "task-id-1"
}

func (s *CreateTaskSuite) TestCreateTask_Success() {
	input := driver.CreateTaskInput{
		Title:       "buy milk",
		Description: "get 2% milk",
	}

	s.mockRepo.EXPECT().Create(s.ctx, mock.MatchedBy(func(t domain.Task) bool {
		return t.ID == s.taskID && t.Title == "buy milk"
	})).Return(nil)

	s.mockPublisher.EXPECT().PublishTaskCreated(s.ctx, mock.MatchedBy(func(e domain.TaskCreated) bool {
		return e.Task.ID == s.taskID
	})).Return(nil)

	result, err := s.usecase.CreateTask(s.ctx, input)

	s.NoError(err)
	s.Equal(s.taskID, result.ID)
	s.Equal("buy milk", result.Title)
	s.Equal("get 2% milk", result.Description)
	s.Equal(domain.StatusTodo, result.Status)
}

func (s *CreateTaskSuite) TestCreateTask_InvalidTitle() {
	input := driver.CreateTaskInput{Title: ""}

	result, err := s.usecase.CreateTask(s.ctx, input)

	s.Error(err)
	s.ErrorIs(err, domain.ErrTitleEmpty)
	s.Empty(result.ID)
}

func (s *CreateTaskSuite) TestCreateTask_RepositoryError() {
	input := driver.CreateTaskInput{Title: "buy milk"}
	repoErr := errors.New("database failed")

	s.mockRepo.EXPECT().Create(s.ctx, mock.AnythingOfType("domain.Task")).Return(repoErr)

	result, err := s.usecase.CreateTask(s.ctx, input)

	s.Error(err)
	s.ErrorIs(err, repoErr)
	s.Empty(result.ID)
}

func (s *CreateTaskSuite) TestCreateTask_PublisherError() {
	input := driver.CreateTaskInput{Title: "buy milk"}
	pubErr := errors.New("publisher failed")

	s.mockRepo.EXPECT().Create(s.ctx, mock.AnythingOfType("domain.Task")).Return(nil)
	s.mockPublisher.EXPECT().PublishTaskCreated(s.ctx, mock.AnythingOfType("domain.TaskCreated")).Return(pubErr)

	result, err := s.usecase.CreateTask(s.ctx, input)

	s.Error(err)
	s.ErrorIs(err, pubErr)
	s.Empty(result.ID)
}

func TestCreateTaskSuite(t *testing.T) {
	suite.Run(t, new(CreateTaskSuite))
}
