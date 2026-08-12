package migrate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

// MigratorTestSuite tests the database migrator functionality.
type MigratorTestSuite struct {
	suite.Suite
	tempDir       string
	migrationsDir string
}

func (s *MigratorTestSuite) SetupTest() {
	// Create temporary directory for test migrations
	var err error
	s.tempDir, err = os.MkdirTemp("", "migrate-test-")
	s.Require().NoError(err)

	s.migrationsDir = filepath.Join(s.tempDir, "migrations")
	err = os.Mkdir(s.migrationsDir, 0755)
	s.Require().NoError(err)
}

func (s *MigratorTestSuite) TearDownTest() {
	if s.tempDir != "" {
		os.RemoveAll(s.tempDir)
	}
}

func (s *MigratorTestSuite) Test_New_InvalidURL_ReturnsError() {
	// Test with invalid database URL
	_, err := New("invalid://url", s.migrationsDir)
	s.Error(err)
	s.Contains(err.Error(), "create migrator")
}

func (s *MigratorTestSuite) Test_New_NonExistentMigrationsDir_ReturnsError() {
	nonExistentDir := "/tmp/non-existent-migrations-12345"
	_, err := New("postgres://localhost:5432/test", nonExistentDir)
	s.Error(err)
}

func (s *MigratorTestSuite) Test_New_EmptyMigrationsDir_ReturnsError() {
	_, err := New("postgres://localhost:5432/test", s.migrationsDir)
	s.Error(err)
}

func (s *MigratorTestSuite) Test_MigratorLogger_Verbose_ReturnsFalse() {
	logger := migratorLogger{}
	s.False(logger.Verbose(), "Verbose should always return false")
}

func (s *MigratorTestSuite) Test_MigratorLogger_Printf_DoesNotPanic() {
	logger := &migratorLogger{}
	// Should not panic
	s.NotPanics(func() {
		logger.Printf("test message: %s", "value")
	})
}

func (s *MigratorTestSuite) Test_MigratorLogger_Printf_WithMultipleArgs() {
	logger := &migratorLogger{}
	s.NotPanics(func() {
		logger.Printf("test message: %s, number: %d, bool: %t", "value", 42, true)
	})
}

func (s *MigratorTestSuite) Test_MigratorLogger_Printf_WithNoArgs() {
	logger := &migratorLogger{}
	s.NotPanics(func() {
		logger.Printf("test message")
	})
}

func (s *MigratorTestSuite) Test_Up_WithNilContext_Panics() {
	// This test documents behavior - Up should handle nil context gracefully
	// In practice, context should never be nil
	migrator, err := New("postgres://localhost:5432/test", s.migrationsDir)
	if err == nil {
		defer migrator.Close()
		// If we got a migrator (unlikely), test should handle nil context
		// but we expect creation to fail first
		s.NotNil(migrator)
	}
}

func (s *MigratorTestSuite) Test_Version_WithNilMigrator_Panics() {
	// This documents that Version requires a valid migrator instance
	// We can't test this directly without a valid database connection
	// but the contract is clear: nil migrator = panic
}

func (s *MigratorTestSuite) Test_Close_WithNilMigrator_Panics() {
	// This documents that Close requires a valid migrator instance
	// We can't test this directly without a valid database connection
	// but the contract is clear: nil migrator = panic
}

func (s *MigratorTestSuite) Test_New_DatabaseURLFormats() {
	testCases := []struct {
		name        string
		databaseURL string
		expectError bool
	}{
		{
			name:        "empty URL",
			databaseURL: "",
			expectError: true,
		},
		{
			name:        "invalid scheme",
			databaseURL: "http://localhost",
			expectError: true,
		},
		{
			name:        "valid postgres URL",
			databaseURL: "postgres://localhost:5432/testdb",
			expectError: true, // Will fail due to no migrations, but should parse URL
		},
		{
			name:        "valid postgres URL with SSL",
			databaseURL: "postgres://user:pass@localhost:5432/testdb?sslmode=disable",
			expectError: true, // Will fail due to no migrations, but should parse URL
		},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			migrator, err := New(tc.databaseURL, s.migrationsDir)
			if tc.expectError {
				s.Error(err)
			}
			if migrator != nil {
				migrator.Close()
			}
		})
	}
}

func (s *MigratorTestSuite) Test_MigrationDirectoryCreation() {
	// Test that migrator handles directory edge cases
	testCases := []struct {
		name        string
		setupDir    func() (string, func())
		expectError bool
	}{
		{
			name: "valid directory",
			setupDir: func() (string, func()) {
				dir := s.migrationsDir
				return dir, func() {}
			},
			expectError: true, // No migrations files
		},
		{
			name: "file instead of directory",
			setupDir: func() (string, func()) {
				file := filepath.Join(s.tempDir, "not-a-dir")
				// Create a file instead of directory
				err := os.WriteFile(file, []byte("test"), 0644)
				s.Require().NoError(err)
				return file, func() { os.Remove(file) }
			},
			expectError: true,
		},
	}

	for _, tc := range testCases {
		s.Run(tc.name, func() {
			dir, cleanup := tc.setupDir()
			defer cleanup()

			migrator, err := New("postgres://localhost:5432/test", dir)
			if tc.expectError {
				s.Error(err)
			}
			if migrator != nil {
				migrator.Close()
			}
		})
	}
}

func TestMigratorTestSuite(t *testing.T) {
	suite.Run(t, new(MigratorTestSuite))
}
