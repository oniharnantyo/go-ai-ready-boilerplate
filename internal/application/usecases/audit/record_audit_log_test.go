package audit

import (
	"context"
	"errors"
	"testing"
	"time"

	reposmocks "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driven/repositories/mocks"
	driver "github.com/oniharnantyo/go-ai-ready-boilerplate/internal/application/ports/driver/usecases/audit"
	"github.com/oniharnantyo/go-ai-ready-boilerplate/internal/domain"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

// RecordAuditLogSuite tests the RecordAuditLog use case.
type RecordAuditLogSuite struct {
	suite.Suite

	mockRepo *reposmocks.MockAuditLogRepository
	usecase  driver.AuditLogRecorder

	ctx   context.Context
	logID domain.ID
	now   time.Time
}

func (s *RecordAuditLogSuite) SetupTest() {
	s.mockRepo = reposmocks.NewMockAuditLogRepository(s.T())

	newID := func() domain.ID { return "log-id-1" }
	s.usecase = NewRecordAuditLogUsecase(s.mockRepo, newID)

	s.ctx = context.Background()
	s.logID = "log-id-1"
	s.now = time.Now()
}

func (s *RecordAuditLogSuite) TestRecordAuditLog_Success() {
	input := driver.RecordAuditLogInput{
		EntityName: "task",
		EntityID:   domain.ID("task-123"),
		Action:     "TASK_CREATED",
		Payload:    `{"title":"buy milk"}`,
	}

	s.mockRepo.EXPECT().Record(s.ctx, mock.MatchedBy(func(log domain.AuditLog) bool {
		return log.ID == s.logID &&
			log.EntityName == "task" &&
			log.EntityID == domain.ID("task-123") &&
			log.Action == "TASK_CREATED"
	})).Return(nil)

	result, err := s.usecase.RecordAuditLog(s.ctx, input)

	s.NoError(err)
	s.Equal(s.logID, result.ID)
	s.Equal("task", result.EntityName)
	s.Equal(domain.ID("task-123"), result.EntityID)
	s.Equal("TASK_CREATED", result.Action)
}

func (s *RecordAuditLogSuite) TestRecordAuditLog_EmptyEntityName() {
	input := driver.RecordAuditLogInput{
		EntityName: "",
		EntityID:   domain.ID("task-123"),
		Action:     "TASK_CREATED",
		Payload:    "payload",
	}

	result, err := s.usecase.RecordAuditLog(s.ctx, input)

	s.Error(err)
	s.ErrorIs(err, domain.ErrAuditEntityEmpty)
	s.Empty(result.ID)
}

func (s *RecordAuditLogSuite) TestRecordAuditLog_EmptyAction() {
	input := driver.RecordAuditLogInput{
		EntityName: "task",
		EntityID:   domain.ID("task-123"),
		Action:     "",
		Payload:    "payload",
	}

	result, err := s.usecase.RecordAuditLog(s.ctx, input)

	s.Error(err)
	s.ErrorIs(err, domain.ErrAuditActionEmpty)
	s.Empty(result.ID)
}

func (s *RecordAuditLogSuite) TestRecordAuditLog_RepositoryError() {
	input := driver.RecordAuditLogInput{
		EntityName: "task",
		EntityID:   domain.ID("task-123"),
		Action:     "TASK_CREATED",
		Payload:    "payload",
	}
	repoErr := errors.New("database failed")

	s.mockRepo.EXPECT().Record(s.ctx, mock.AnythingOfType("domain.AuditLog")).Return(repoErr)

	result, err := s.usecase.RecordAuditLog(s.ctx, input)

	s.Error(err)
	s.ErrorIs(err, repoErr)
	s.Empty(result.ID)
}

func TestRecordAuditLogSuite(t *testing.T) {
	suite.Run(t, new(RecordAuditLogSuite))
}
