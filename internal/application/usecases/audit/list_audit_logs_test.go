package audit

import (
	"context"
	"errors"
	"testing"

	reposmocks "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories/mocks"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
	"github.com/stretchr/testify/suite"
)

// ListAuditLogsSuite tests the ListAuditLogs use case.
type ListAuditLogsSuite struct {
	suite.Suite

	mockRepo *reposmocks.MockAuditLogRepository
	usecase  driver.AuditLogLister

	ctx context.Context
}

func (s *ListAuditLogsSuite) SetupTest() {
	s.mockRepo = reposmocks.NewMockAuditLogRepository(s.T())
	s.usecase = NewListAuditLogsUsecase(s.mockRepo)

	s.ctx = context.Background()
}

func (s *ListAuditLogsSuite) TestListAuditLogs_ByEntity() {
	expectedLogs := []domain.AuditLog{
		{ID: domain.ID("log-1"), EntityName: "task", EntityID: domain.ID("task-123"), Action: "TASK_CREATED"},
		{ID: domain.ID("log-2"), EntityName: "task", EntityID: domain.ID("task-123"), Action: "TASK_UPDATED"},
	}

	s.mockRepo.EXPECT().ListByEntity(s.ctx, "task", domain.ID("task-123")).Return(expectedLogs, nil)

	result, err := s.usecase.ListAuditLogs(s.ctx, "task", domain.ID("task-123"))

	s.NoError(err)
	s.Len(result, 2)
	s.Equal(domain.ID("log-1"), result[0].ID)
	s.Equal("TASK_CREATED", result[0].Action)
	s.Equal(domain.ID("log-2"), result[1].ID)
	s.Equal("TASK_UPDATED", result[1].Action)
}

func (s *ListAuditLogsSuite) TestListAuditLogs_Recent() {
	expectedLogs := []domain.AuditLog{
		{ID: domain.ID("log-1"), EntityName: "task", EntityID: domain.ID("task-1"), Action: "TASK_CREATED"},
		{ID: domain.ID("log-2"), EntityName: "user", EntityID: domain.ID("user-1"), Action: "USER_CREATED"},
	}

	s.mockRepo.EXPECT().List(s.ctx, 100).Return(expectedLogs, nil)

	result, err := s.usecase.ListAuditLogs(s.ctx, "", "")

	s.NoError(err)
	s.Len(result, 2)
}

func (s *ListAuditLogsSuite) TestListAuditLogs_EmptyResult() {
	emptyLogs := []domain.AuditLog{}

	s.mockRepo.EXPECT().ListByEntity(s.ctx, "task", domain.ID("nonexistent")).Return(emptyLogs, nil)

	result, err := s.usecase.ListAuditLogs(s.ctx, "task", domain.ID("nonexistent"))

	s.NoError(err)
	s.Empty(result)
	s.Len(result, 0)
}

func (s *ListAuditLogsSuite) TestListAuditLogs_RepositoryError() {
	repoErr := errors.New("database failed")

	s.mockRepo.EXPECT().ListByEntity(s.ctx, "task", domain.ID("task-123")).Return([]domain.AuditLog{}, repoErr)

	result, err := s.usecase.ListAuditLogs(s.ctx, "task", domain.ID("task-123"))

	s.Error(err)
	s.ErrorIs(err, repoErr)
	s.Empty(result)
}

func TestListAuditLogsSuite(t *testing.T) {
	suite.Run(t, new(ListAuditLogsSuite))
}
