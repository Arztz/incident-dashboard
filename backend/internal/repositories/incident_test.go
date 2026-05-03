package repositories

import (
	"testing"
	"time"

	"incident-dashboard/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

// =============================================================================
// INCIDENT REPOSITORY TESTS (Using SQL Mock)
// =============================================================================

func newIncidentMockDB(t *testing.T) (*sqlmock.Rows, *sqlmock.Rows) {
	// Mock row data for incident
	incidentColumns := []string{
		"id", "title", "description", "status", "priority", "severity",
		"affected_service", "tags", "resolution", "created_by", "assigned_to",
		"created_at", "updated_at", "resolved_at",
	}
	
	// Single incident row
	incidentRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			"550e8400-e29b-41d4-a716-446655440000",
			"Database connection timeout",
			"Users cannot connect to the database",
			"open",
			"urgent",
			"high",
			"auth-service",
			"{}",
			nil,
			"123e4567-e89b-12d3-a456-426614174000",
			nil,
			time.Now(),
			time.Now(),
			nil,
		)

	// Count row
	countRow := sqlmock.NewRows([]string{"count"}).AddRow(1)

	return incidentRow, countRow
}

func TestIncidentRepository_GetByID_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	testID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	incidentRow, _ := newIncidentMockDB(t)
	
	mock.ExpectQuery("SELECT id, title, description, status, priority, severity").
		WithArgs(testID).
		WillReturnRows(incidentRow)

	incident, err := repo.GetByID(testID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if incident.Title != "Database connection timeout" {
		t.Errorf("Title = %q, want %q", incident.Title, "Database connection timeout")
	}
	if incident.Status != "open" {
		t.Errorf("Status = %q, want %q", incident.Status, "open")
	}
	if incident.Priority != "urgent" {
		t.Errorf("Priority = %q, want %q", incident.Priority, "urgent")
	}
	if incident.AffectedService != "auth-service" {
		t.Errorf("AffectedService = %q, want %q", incident.AffectedService, "auth-service")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_GetByID_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	testID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	mock.ExpectQuery("SELECT id, title, description, status, priority, severity").
		WithArgs(testID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "description", "status", "priority", "severity",
			"affected_service", "tags", "resolution", "created_by", "assigned_to",
			"created_at", "updated_at", "resolved_at",
		}))

	_, err = repo.GetByID(testID)
	if err != models.ErrNotFound {
		t.Errorf("GetByID() error = %v, want ErrNotFound", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_List_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)

	// Mock count query
	countRow := sqlmock.NewRows([]string{"count"}).AddRow(1)

	// Mock list query
	incidentColumns := []string{
		"id", "title", "description", "status", "priority", "severity",
		"affected_service", "tags", "resolution", "created_by", "assigned_to",
		"created_at", "updated_at", "resolved_at",
	}
	incidentRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			"550e8400-e29b-41d4-a716-446655440000",
			"Database connection timeout",
			"Users cannot connect to the database",
			"open",
			"urgent",
			"high",
			"auth-service",
			"{}",
			nil,
			"123e4567-e89b-12d3-a456-426614174000",
			nil,
			time.Now(),
			time.Now(),
			nil,
		)

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM incidents").
		WillReturnRows(countRow)
	mock.ExpectQuery("SELECT i\\.id, i\\.title, i\\.description").
		WillReturnRows(incidentRow)

	result, err := repo.List(1, 20, nil)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if len(result.Incidents) != 1 {
		t.Errorf("Incidents length = %d, want 1", len(result.Incidents))
	}
	if result.Page != 1 {
		t.Errorf("Page = %d, want 1", result.Page)
	}
	if result.PageSize != 20 {
		t.Errorf("PageSize = %d, want 20", result.PageSize)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_List_WithFilters(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)

	filters := map[string]interface{}{
		"status":   "open",
		"priority": "urgent",
	}

	countRow := sqlmock.NewRows([]string{"count"}).AddRow(1)

	incidentColumns := []string{
		"id", "title", "description", "status", "priority", "severity",
		"affected_service", "tags", "resolution", "created_by", "assigned_to",
		"created_at", "updated_at", "resolved_at",
	}
	incidentRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			"550e8400-e29b-41d4-a716-446655440000",
			"Database issue",
			"Description",
			"open",
			"urgent",
			"high",
			"auth-service",
			"{}",
			nil,
			"123e4567-e89b-12d3-a456-426614174000",
			nil,
			time.Now(),
			time.Now(),
			nil,
		)

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM incidents").
		WithArgs("open", "urgent").
		WillReturnRows(countRow)
	mock.ExpectQuery("SELECT i\\.id, i\\.title, i\\.description").
		WillReturnRows(incidentRow)

	result, err := repo.List(1, 20, filters)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_List_Pagination(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)

	// Test page 2 with pageSize 10
	countRow := sqlmock.NewRows([]string{"count"}).AddRow(25)
	emptyRows := sqlmock.NewRows([]string{
		"id", "title", "description", "status", "priority", "severity",
		"affected_service", "tags", "resolution", "created_by", "assigned_to",
		"created_at", "updated_at", "resolved_at",
	})

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM incidents").
		WillReturnRows(countRow)
	mock.ExpectQuery("SELECT i\\.id, i\\.title, i\\.description").
		WillReturnRows(emptyRows)

	result, err := repo.List(2, 10, nil)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if result.Page != 2 {
		t.Errorf("Page = %d, want 2", result.Page)
	}
	if result.PageSize != 10 {
		t.Errorf("PageSize = %d, want 10", result.PageSize)
	}
	if result.TotalPages != 3 {
		t.Errorf("TotalPages = %d, want 3", result.TotalPages)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_Create_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	userID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	req := &models.CreateIncidentRequest{
		Title:           "New incident",
		Description:     "Description of the incident",
		AffectedService: "auth-service",
		Priority:        "normal",
		Severity:        "medium",
	}

	incidentColumns := []string{
		"id", "title", "description", "status", "priority", "severity",
		"affected_service", "tags", "resolution", "created_by", "assigned_to",
		"created_at", "updated_at", "resolved_at",
	}
	incidentRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			"550e8400-e29b-41d4-a716-446655440000",
			req.Title,
			req.Description,
			"open",
			req.Priority,
			req.Severity,
			req.AffectedService,
			"{}",
			nil,
			userID,
			nil,
			time.Now(),
			time.Now(),
			nil,
		)

	mock.ExpectQuery("INSERT INTO incidents").
		WithArgs(req.Title, req.Description, req.AffectedService, "{}", req.Priority, req.Severity, userID).
		WillReturnRows(incidentRow)

	incident, err := repo.Create(req, userID)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if incident.Title != req.Title {
		t.Errorf("Title = %q, want %q", incident.Title, req.Title)
	}
	if incident.Status != "open" {
		t.Errorf("Status = %q, want %q", incident.Status, "open")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_Update_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	// First, GetByID is called to check existence
	incidentColumns := []string{
		"id", "title", "description", "status", "priority", "severity",
		"affected_service", "tags", "resolution", "created_by", "assigned_to",
		"created_at", "updated_at", "resolved_at",
	}
	existingRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			incidentID,
			"Original title",
			"Original description",
			"open",
			"normal",
			"medium",
			"auth-service",
			"{}",
			nil,
			"123e4567-e89b-12d3-a456-426614174000",
			nil,
			time.Now(),
			time.Now(),
			nil,
		)

	mock.ExpectQuery("SELECT id, title, description, status, priority, severity").
		WithArgs(incidentID).
		WillReturnRows(existingRow)

	// Update call
	newTitle := "Updated title"
	req := &models.UpdateIncidentRequest{
		Title: &newTitle,
	}

	updateRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			incidentID,
			newTitle,
			"Original description",
			"open",
			"normal",
			"medium",
			"auth-service",
			"{}",
			nil,
			"123e4567-e89b-12d3-a456-426614174000",
			nil,
			time.Now(),
			time.Now(),
			nil,
		)

	mock.ExpectQuery("UPDATE incidents").
		WillReturnRows(updateRow)

	incident, err := repo.Update(incidentID, req)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if incident.Title != newTitle {
		t.Errorf("Title = %q, want %q", incident.Title, newTitle)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_Update_StatusChangeToResolved(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	// First, GetByID is called
	incidentColumns := []string{
		"id", "title", "description", "status", "priority", "severity",
		"affected_service", "tags", "resolution", "created_by", "assigned_to",
		"created_at", "updated_at", "resolved_at",
	}
	existingRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			incidentID,
			"Title",
			"Description",
			"open",
			"normal",
			"medium",
			"auth-service",
			"{}",
			nil,
			"123e4567-e89b-12d3-a456-426614174000",
			nil,
			time.Now(),
			time.Now(),
			nil,
		)

	mock.ExpectQuery("SELECT id, title, description, status, priority, severity").
		WithArgs(incidentID).
		WillReturnRows(existingRow)

	// Update to resolved status
	newStatus := "resolved"
	req := &models.UpdateIncidentRequest{
		Status: &newStatus,
	}

	resolvedTime := time.Now()
	updateRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			incidentID,
			"Title",
			"Description",
			"resolved",
			"normal",
			"medium",
			"auth-service",
			"{}",
			nil,
			"123e4567-e89b-12d3-a456-426614174000",
			nil,
			time.Now(),
			time.Now(),
			resolvedTime,
		)

	mock.ExpectQuery("UPDATE incidents").
		WillReturnRows(updateRow)

	incident, err := repo.Update(incidentID, req)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if incident.Status != "resolved" {
		t.Errorf("Status = %q, want %q", incident.Status, "resolved")
	}
	if incident.ResolvedAt == nil {
		t.Error("ResolvedAt should be set when status changes to resolved")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_Delete_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	mock.ExpectExec("DELETE FROM incidents").
		WithArgs(incidentID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.Delete(incidentID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_Delete_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	mock.ExpectExec("DELETE FROM incidents").
		WithArgs(incidentID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = repo.Delete(incidentID)
	if err != models.ErrNotFound {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_LinkSkill_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	skillID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	// GetByID check
	incidentColumns := []string{
		"id", "title", "description", "status", "priority", "severity",
		"affected_service", "tags", "resolution", "created_by", "assigned_to",
		"created_at", "updated_at", "resolved_at",
	}
	incidentRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			incidentID,
			"Title",
			"Description",
			"open",
			"normal",
			"medium",
			"auth-service",
			"{}",
			nil,
			"123e4567-e89b-12d3-a456-426614174000",
			nil,
			time.Now(),
			time.Now(),
			nil,
		)

	mock.ExpectQuery("SELECT id, title, description, status, priority, severity").
		WithArgs(incidentID).
		WillReturnRows(incidentRow)

	mock.ExpectExec("INSERT INTO incident_skills").
		WithArgs(incidentID, skillID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.LinkSkill(incidentID, skillID)
	if err != nil {
		t.Fatalf("LinkSkill() error = %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_LinkSkill_AlreadyLinked(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	skillID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	// GetByID check
	incidentColumns := []string{
		"id", "title", "description", "status", "priority", "severity",
		"affected_service", "tags", "resolution", "created_by", "assigned_to",
		"created_at", "updated_at", "resolved_at",
	}
	incidentRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			incidentID,
			"Title",
			"Description",
			"open",
			"normal",
			"medium",
			"auth-service",
			"{}",
			nil,
			"123e4567-e89b-12d3-a456-426614174000",
			nil,
			time.Now(),
			time.Now(),
			nil,
		)

	mock.ExpectQuery("SELECT id, title, description, status, priority, severity").
		WithArgs(incidentID).
		WillReturnRows(incidentRow)

	mock.ExpectExec("INSERT INTO incident_skills").
		WithArgs(incidentID, skillID).
		WillReturnError(errUniqueViolation)

	err = repo.LinkSkill(incidentID, skillID)
	if err == nil {
		t.Error("Expected error for duplicate link")
	}
	if err != nil && err.Error() != errUniqueViolation.Error() {
		t.Errorf("LinkSkill() error = %v, want %v", err, errUniqueViolation)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_UnlinkSkill_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	skillID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	mock.ExpectExec("DELETE FROM incident_skills").
		WithArgs(incidentID, skillID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.UnlinkSkill(incidentID, skillID)
	if err != nil {
		t.Fatalf("UnlinkSkill() error = %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_GetLinkedSkills_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	// GetByID check
	incidentColumns := []string{
		"id", "title", "description", "status", "priority", "severity",
		"affected_service", "tags", "resolution", "created_by", "assigned_to",
		"created_at", "updated_at", "resolved_at",
	}
	incidentRow := sqlmock.NewRows(incidentColumns).
		AddRow(
			incidentID,
			"Title",
			"Description",
			"open",
			"normal",
			"medium",
			"auth-service",
			"{}",
			nil,
			"123e4567-e89b-12d3-a456-426614174000",
			nil,
			time.Now(),
			time.Now(),
			nil,
		)

	mock.ExpectQuery("SELECT id, title, description, status, priority, severity").
		WithArgs(incidentID).
		WillReturnRows(incidentRow)

	// Get linked skills query
	skillID1 := "11111111-1111-1111-1111-111111111111"
	skillID2 := "22222222-2222-2222-2222-222222222222"
	skillRows := sqlmock.NewRows([]string{"skill_id"}).
		AddRow(skillID1).
		AddRow(skillID2)

	mock.ExpectQuery("SELECT skill_id FROM incident_skills").
		WithArgs(incidentID).
		WillReturnRows(skillRows)

	skillIDs, err := repo.GetLinkedSkills(incidentID)
	if err != nil {
		t.Fatalf("GetLinkedSkills() error = %v", err)
	}

	if len(skillIDs) != 2 {
		t.Errorf("len(skillIDs) = %d, want 2", len(skillIDs))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestIncidentRepository_List_PageSizeLimits(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewIncidentRepository(db)

	testCases := []struct {
		name     string
		pageSize int
		wantSize int
	}{
		{"default", 0, 20},
		{"negative", -5, 20},
		{"too large", 200, 100},
		{"valid small", 10, 10},
		{"valid max", 100, 100},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			countRow := sqlmock.NewRows([]string{"count"}).AddRow(0)
			emptyRows := sqlmock.NewRows([]string{
				"id", "title", "description", "status", "priority", "severity",
				"affected_service", "tags", "resolution", "created_by", "assigned_to",
				"created_at", "updated_at", "resolved_at",
			})

			mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM incidents").
				WillReturnRows(countRow)
			mock.ExpectQuery("SELECT i\\.id, i\\.title, i\\.description").
				WillReturnRows(emptyRows)

			result, err := repo.List(1, tc.pageSize, nil)
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}

			if result.PageSize != tc.wantSize {
				t.Errorf("PageSize = %d, want %d", result.PageSize, tc.wantSize)
			}
		})
	}
}



// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

var errUniqueViolation = &testErr{msg: "pq: duplicate key value violates unique constraint"}

type testErr struct {
	msg string
}

func (e *testErr) Error() string {
	return e.msg
}
