package task

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/task"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
)

// Mock repositories
type MockUnitOfWork struct {
	mock.Mock
}

func (m *MockUnitOfWork) Do(ctx context.Context, fn func(context.Context) error) error {
	args := m.Called(ctx, mock.Anything)
	// Execute the function if no error
	if args.Error(0) == nil && fn != nil {
		return fn(ctx)
	}
	return args.Error(0)
}

type MockTaskRepository struct {
	mock.Mock
}

func (m *MockTaskRepository) Create(ctx context.Context, task domain.Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *MockTaskRepository) GetByID(ctx context.Context, id domain.ID) (domain.Task, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(domain.Task), args.Error(1)
}

func (m *MockTaskRepository) Update(ctx context.Context, task domain.Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *MockTaskRepository) Delete(ctx context.Context, id domain.ID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTaskRepository) List(ctx context.Context, status domain.Status) ([]domain.Task, error) {
	args := m.Called(ctx, status)
	return args.Get(0).([]domain.Task), args.Error(1)
}

func (m *MockTaskRepository) Ping(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

// Mock publisher
type MockTaskEventPublisher struct {
	mock.Mock
}

func (m *MockTaskEventPublisher) PublishTaskCreated(ctx context.Context, event domain.TaskCreated) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

// CreateTasksBatchTestSuite tests the batch task creation use case.
type CreateTasksBatchTestSuite struct {
	suite.Suite
	usecase       driver.TasksBatchCreator
	mockUoW       *MockUnitOfWork
	mockStore     *MockTaskRepository
	mockPublisher *MockTaskEventPublisher
	idCounter     int
	testTime      time.Time
}

func (s *CreateTasksBatchTestSuite) SetupTest() {
	s.mockUoW = &MockUnitOfWork{}
	s.mockStore = &MockTaskRepository{}
	s.mockPublisher = &MockTaskEventPublisher{}
	s.idCounter = 0
	s.testTime = time.Now()

	// Create an ID generator that returns unique IDs
	s.usecase = NewCreateTasksBatchUsecase(
		s.mockUoW,
		s.mockStore,
		s.mockPublisher,
		func() domain.ID {
			s.idCounter++
			return domain.ID("test-id-" + string(rune(s.idCounter)))
		},
	)
}

func (s *CreateTasksBatchTestSuite) TearDownTest() {
	s.usecase = nil
}

func (s *CreateTasksBatchTestSuite) Test_CreateTasksBatch_EmptyInput_ReturnsEmpty() {
	s.mockUoW.On("Do", mock.Anything, mock.Anything).Return(nil)

	ctx := context.Background()
	result, err := s.usecase.CreateTasksBatch(ctx, []driver.CreateTaskInput{})

	s.NoError(err)
	s.Len(result, 0)
	s.mockUoW.AssertNotCalled(s.T(), "Do", mock.Anything, mock.Anything)
}

func (s *CreateTasksBatchTestSuite) Test_CreateTasksBatch_SingleTask_ReturnsCreated() {
	future := time.Now().Add(24 * time.Hour)
	inputs := []driver.CreateTaskInput{
		{
			Title:       "Test Task",
			Description: "Test Description",
			DueAt:       &future,
		},
	}

	s.mockUoW.On("Do", mock.Anything, mock.Anything).Return(nil)
	s.mockStore.On("Create", mock.Anything, mock.MatchedBy(func(task domain.Task) bool {
		return task.Title == "Test Task" && task.Description == "Test Description"
	})).Return(nil)
	s.mockPublisher.On("PublishTaskCreated", mock.Anything, mock.MatchedBy(func(event domain.TaskCreated) bool {
		return event.Task.Title == "Test Task"
	})).Return(nil)

	ctx := context.Background()
	result, err := s.usecase.CreateTasksBatch(ctx, inputs)

	s.NoError(err)
	s.Len(result, 1)
	s.Equal("Test Task", result[0].Title)
	s.Equal("Test Description", result[0].Description)

	s.mockUoW.AssertExpectations(s.T())
	s.mockStore.AssertExpectations(s.T())
	s.mockPublisher.AssertExpectations(s.T())
}

func (s *CreateTasksBatchTestSuite) Test_CreateTasksBatch_MultipleTasks_ReturnsAllCreated() {
	inputs := []driver.CreateTaskInput{
		{Title: "Task 1", Description: "Description 1"},
		{Title: "Task 2", Description: "Description 2"},
		{Title: "Task 3", Description: "Description 3"},
	}

	s.mockUoW.On("Do", mock.Anything, mock.Anything).Return(nil)
	s.mockStore.On("Create", mock.Anything, mock.Anything).Return(nil).Times(3)
	s.mockPublisher.On("PublishTaskCreated", mock.Anything, mock.Anything).Return(nil).Times(3)

	ctx := context.Background()
	result, err := s.usecase.CreateTasksBatch(ctx, inputs)

	s.NoError(err)
	s.Len(result, 3)
	s.Equal("Task 1", result[0].Title)
	s.Equal("Task 2", result[1].Title)
	s.Equal("Task 3", result[2].Title)

	s.mockUoW.AssertExpectations(s.T())
	s.mockStore.AssertExpectations(s.T())
	s.mockPublisher.AssertExpectations(s.T())
}

func (s *CreateTasksBatchTestSuite) Test_CreateTasksBatch_InvalidTask_ReturnsError() {
	inputs := []driver.CreateTaskInput{
		{Title: "", Description: "Invalid task"},
	}

	ctx := context.Background()
	result, err := s.usecase.CreateTasksBatch(ctx, inputs)

	s.Error(err)
	s.Len(result, 0)
	s.Equal(domain.ErrTitleEmpty, err)
}

func (s *CreateTasksBatchTestSuite) Test_CreateTasksBatch_TransactionFailure_ReturnsError() {
	inputs := []driver.CreateTaskInput{
		{Title: "Task 1", Description: "Description 1"},
	}

	s.mockUoW.On("Do", mock.Anything, mock.Anything).Return(errors.New("transaction failed"))

	ctx := context.Background()
	result, err := s.usecase.CreateTasksBatch(ctx, inputs)

	s.Error(err)
	s.Contains(err.Error(), "transaction failed")
	s.Len(result, 0)

	s.mockUoW.AssertExpectations(s.T())
}

func (s *CreateTasksBatchTestSuite) Test_CreateTasksBatch_StoreFailure_ReturnsError() {
	inputs := []driver.CreateTaskInput{
		{Title: "Task 1", Description: "Description 1"},
	}

	s.mockUoW.On("Do", mock.Anything, mock.Anything).Return(nil)
	s.mockStore.On("Create", mock.Anything, mock.Anything).Return(errors.New("database error"))

	ctx := context.Background()
	result, err := s.usecase.CreateTasksBatch(ctx, inputs)

	s.Error(err)
	s.Contains(err.Error(), "database error")
	s.Len(result, 0)

	s.mockUoW.AssertExpectations(s.T())
	s.mockStore.AssertExpectations(s.T())
}

func (s *CreateTasksBatchTestSuite) Test_CreateTasksBatch_PublisherFailure_ReturnsError() {
	inputs := []driver.CreateTaskInput{
		{Title: "Task 1", Description: "Description 1"},
	}

	s.mockUoW.On("Do", mock.Anything, mock.Anything).Return(nil)
	s.mockStore.On("Create", mock.Anything, mock.Anything).Return(nil)
	s.mockPublisher.On("PublishTaskCreated", mock.Anything, mock.Anything).Return(errors.New("publish failed"))

	ctx := context.Background()
	result, err := s.usecase.CreateTasksBatch(ctx, inputs)

	s.Error(err)
	s.Contains(err.Error(), "publish failed")
	s.Len(result, 0)

	s.mockUoW.AssertExpectations(s.T())
	s.mockStore.AssertExpectations(s.T())
	s.mockPublisher.AssertExpectations(s.T())
}

func (s *CreateTasksBatchTestSuite) Test_CreateTasksBatch_GeneratesUniqueIDs() {
	inputs := []driver.CreateTaskInput{
		{Title: "Task 1", Description: "Description 1"},
		{Title: "Task 2", Description: "Description 2"},
	}

	s.mockUoW.On("Do", mock.Anything, mock.Anything).Return(nil)
	s.mockStore.On("Create", mock.Anything, mock.Anything).Return(nil)
	s.mockPublisher.On("PublishTaskCreated", mock.Anything, mock.Anything).Return(nil)

	ctx := context.Background()
	result, err := s.usecase.CreateTasksBatch(ctx, inputs)

	s.NoError(err)
	s.Len(result, 2)
	// IDs should be different (in real implementation, this would use an ID generator)
	s.NotEqual(result[0].ID, result[1].ID)

	s.mockUoW.AssertExpectations(s.T())
	s.mockStore.AssertExpectations(s.T())
	s.mockPublisher.AssertExpectations(s.T())
}

func (s *CreateTasksBatchTestSuite) Test_NewCreateTasksBatchUsecase_ReturnsUsecase() {
	uoW := &MockUnitOfWork{}
	store := &MockTaskRepository{}
	publisher := &MockTaskEventPublisher{}

	usecase := NewCreateTasksBatchUsecase(uoW, store, publisher, func() domain.ID { return "test" })

	s.NotNil(usecase)
	s.IsType(&CreateTasksBatchUsecase{}, usecase)
}

func TestCreateTasksBatchTestSuite(t *testing.T) {
	suite.Run(t, new(CreateTasksBatchTestSuite))
}
