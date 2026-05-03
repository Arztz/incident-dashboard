package repositories

import (
	"context"
	"testing"
	"time"

	"incident-dashboard/internal/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

// =============================================================================
// SKILL REPOSITORY TESTS (Using SQL Mock)
// =============================================================================

func newSkillMockRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "title", "content", "category", "tags", "author_id", "created_at", "updated_at",
	})
}

func TestSkillRepository_GetByID_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	skillID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	authorID := "123e4567-e89b-12d3-a456-426614174000"

	skillRow := sqlmock.NewRows([]string{
		"id", "title", "content", "category", "tags", "author_id", "created_at", "updated_at",
	}).AddRow(
		skillID,
		"Database Connection Troubleshooting",
		"This document describes how to troubleshoot database connection issues...",
		"troubleshooting",
		"{database,network,ssh}",
		authorID,
		time.Now(),
		time.Now(),
	)

	mock.ExpectQuery("SELECT id, title, content, category, tags, author_id, created_at, updated_at").
		WithArgs(skillID).
		WillReturnRows(skillRow)

	skill, err := repo.GetByID(context.Background(), skillID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if skill.Title != "Database Connection Troubleshooting" {
		t.Errorf("Title = %q, want %q", skill.Title, "Database Connection Troubleshooting")
	}
	if skill.Content != "This document describes how to troubleshoot database connection issues..." {
		t.Errorf("Content mismatch")
	}
	if skill.Category != "troubleshooting" {
		t.Errorf("Category = %q, want %q", skill.Category, "troubleshooting")
	}
	if len(skill.Tags) != 3 {
		t.Errorf("Tags length = %d, want 3", len(skill.Tags))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_GetByID_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	skillID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	mock.ExpectQuery("SELECT id, title, content, category, tags, author_id, created_at, updated_at").
		WithArgs(skillID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "content", "category", "tags", "author_id", "created_at", "updated_at",
		}))

	_, err = repo.GetByID(context.Background(), skillID)
	if err != models.ErrNotFound {
		t.Errorf("GetByID() error = %v, want ErrNotFound", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_List_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)

	// Mock count query
	countRow := sqlmock.NewRows([]string{"count"}).AddRow(1)

	// Mock list query
	skillRow := sqlmock.NewRows([]string{
		"id", "title", "content", "category", "tags", "author_id", "created_at", "updated_at",
	}).AddRow(
		"550e8400-e29b-41d4-a716-446655440000",
		"Database Troubleshooting",
		"Content here",
		"troubleshooting",
		"{database}",
		"123e4567-e89b-12d3-a456-426614174000",
		time.Now(),
		time.Now(),
	)

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM skills").
		WillReturnRows(countRow)
	mock.ExpectQuery("SELECT id, title, content, category, tags, author_id, created_at, updated_at").
		WillReturnRows(skillRow)

	result, err := repo.List(context.Background(), 1, 20, nil)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if len(result.Skills) != 1 {
		t.Errorf("Skills length = %d, want 1", len(result.Skills))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_List_WithFilters(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)

	filters := map[string]interface{}{
		"category": "troubleshooting",
		"tags":     []string{"database", "network"},
	}

	countRow := sqlmock.NewRows([]string{"count"}).AddRow(1)

	skillRow := sqlmock.NewRows([]string{
		"id", "title", "content", "category", "tags", "author_id", "created_at", "updated_at",
	}).AddRow(
		"550e8400-e29b-41d4-a716-446655440000",
		"Database Troubleshooting",
		"Content",
		"troubleshooting",
		"{database,network}",
		"123e4567-e89b-12d3-a456-426614174000",
		time.Now(),
		time.Now(),
	)

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM skills").
		WillReturnRows(countRow)
	mock.ExpectQuery("SELECT id, title, content, category, tags, author_id, created_at, updated_at").
		WillReturnRows(skillRow)

	result, err := repo.List(context.Background(), 1, 20, filters)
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

func TestSkillRepository_List_Pagination(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)

	countRow := sqlmock.NewRows([]string{"count"}).AddRow(25)
	emptyRows := sqlmock.NewRows([]string{
		"id", "title", "content", "category", "tags", "author_id", "created_at", "updated_at",
	})

	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM skills").
		WillReturnRows(countRow)
	mock.ExpectQuery("SELECT id, title, content, category, tags, author_id, created_at, updated_at").
		WillReturnRows(emptyRows)

	result, err := repo.List(context.Background(), 2, 10, nil)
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

func TestSkillRepository_Create_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	authorID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	req := &models.CreateSkillRequest{
		Title:    "Database Troubleshooting",
		Content:  "This document describes how to troubleshoot...",
		Category: "troubleshooting",
		Tags:     []string{"database", "network"},
	}

	skillColumns := []string{
		"id", "title", "content", "category", "tags", "author_id", "created_at", "updated_at",
	}
	skillRow := sqlmock.NewRows(skillColumns).AddRow(
		"550e8400-e29b-41d4-a716-446655440000",
		req.Title,
		req.Content,
		req.Category,
		"{database,network}",
		authorID,
		time.Now(),
		time.Now(),
	)

	mock.ExpectQuery("INSERT INTO skills").
		WillReturnRows(skillRow)

	skill, err := repo.Create(context.Background(), req, authorID)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if skill.Title != req.Title {
		t.Errorf("Title = %q, want %q", skill.Title, req.Title)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_Delete_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	skillID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	mock.ExpectExec("DELETE FROM skills").
		WithArgs(skillID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.Delete(context.Background(), skillID)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_Delete_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	skillID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	mock.ExpectExec("DELETE FROM skills").
		WithArgs(skillID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = repo.Delete(context.Background(), skillID)
	if err != models.ErrNotFound {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_TitleExists_True(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)

	existsRow := sqlmock.NewRows([]string{"exists"}).AddRow(true)
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs("Database Troubleshooting").
		WillReturnRows(existsRow)

	exists, err := repo.TitleExists(context.Background(), "Database Troubleshooting", nil)
	if err != nil {
		t.Fatalf("TitleExists() error = %v", err)
	}
	if !exists {
		t.Error("TitleExists() = false, want true")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_TitleExists_False(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)

	existsRow := sqlmock.NewRows([]string{"exists"}).AddRow(false)
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs("Non-existent Title").
		WillReturnRows(existsRow)

	exists, err := repo.TitleExists(context.Background(), "Non-existent Title", nil)
	if err != nil {
		t.Fatalf("TitleExists() error = %v", err)
	}
	if exists {
		t.Error("TitleExists() = true, want false")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_LinkToIncident_SkillNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	skillID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	// SkillExists check returns false
	existsRow := sqlmock.NewRows([]string{"exists"}).AddRow(false)
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs(skillID).
		WillReturnRows(existsRow)

	err = repo.LinkToIncident(context.Background(), incidentID, skillID)
	if err != models.ErrNotFound {
		t.Errorf("LinkToIncident() error = %v, want ErrNotFound", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_UnlinkFromIncident_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	skillID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	mock.ExpectExec("DELETE FROM incident_skills").
		WithArgs(incidentID, skillID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = repo.UnlinkFromIncident(context.Background(), incidentID, skillID)
	if err != nil {
		t.Fatalf("UnlinkFromIncident() error = %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_GetLinkedIncidents_SkillNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	skillID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	// SkillExists check returns false
	existsRow := sqlmock.NewRows([]string{"exists"}).AddRow(false)
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs(skillID).
		WillReturnRows(existsRow)

	_, err = repo.GetLinkedIncidents(context.Background(), skillID)
	if err != models.ErrNotFound {
		t.Errorf("GetLinkedIncidents() error = %v, want ErrNotFound", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_LinkExists_True(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	skillID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	existsRow := sqlmock.NewRows([]string{"exists"}).AddRow(true)
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs(incidentID, skillID).
		WillReturnRows(existsRow)

	exists, err := repo.LinkExists(context.Background(), incidentID, skillID)
	if err != nil {
		t.Fatalf("LinkExists() error = %v", err)
	}
	if !exists {
		t.Error("LinkExists() = false, want true")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_LinkExists_False(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	incidentID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	skillID := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")

	existsRow := sqlmock.NewRows([]string{"exists"}).AddRow(false)
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs(incidentID, skillID).
		WillReturnRows(existsRow)

	exists, err := repo.LinkExists(context.Background(), incidentID, skillID)
	if err != nil {
		t.Fatalf("LinkExists() error = %v", err)
	}
	if exists {
		t.Error("LinkExists() = true, want false")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_SkillExists_True(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	skillID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	existsRow := sqlmock.NewRows([]string{"exists"}).AddRow(true)
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs(skillID).
		WillReturnRows(existsRow)

	exists, err := repo.SkillExists(context.Background(), skillID)
	if err != nil {
		t.Fatalf("SkillExists() error = %v", err)
	}
	if !exists {
		t.Error("SkillExists() = false, want true")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_SkillExists_False(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)
	skillID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")

	existsRow := sqlmock.NewRows([]string{"exists"}).AddRow(false)
	mock.ExpectQuery("SELECT EXISTS").
		WithArgs(skillID).
		WillReturnRows(existsRow)

	exists, err := repo.SkillExists(context.Background(), skillID)
	if err != nil {
		t.Fatalf("SkillExists() error = %v", err)
	}
	if exists {
		t.Error("SkillExists() = true, want false")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestSkillRepository_List_PageSizeLimits(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewSkillRepository(db)

	testCases := []struct {
		name     string
		pageSize int
		wantSize int
	}{
		{name: "default", pageSize: 0, wantSize: 20},
		{name: "negative", pageSize: -5, wantSize: 20},
		{name: "too large", pageSize: 200, wantSize: 100},
		{name: "valid small", pageSize: 10, wantSize: 10},
		{name: "valid max", pageSize: 100, wantSize: 100},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			countRow := sqlmock.NewRows([]string{"count"}).AddRow(0)
			emptyRows := sqlmock.NewRows([]string{
				"id", "title", "content", "category", "tags", "author_id", "created_at", "updated_at",
			})

			mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM skills").
				WillReturnRows(countRow)
			mock.ExpectQuery("SELECT id, title, content, category, tags, author_id, created_at, updated_at").
				WillReturnRows(emptyRows)

			result, err := repo.List(context.Background(), 1, tc.pageSize, nil)
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}

			if result.PageSize != tc.wantSize {
				t.Errorf("PageSize = %d, want %d", result.PageSize, tc.wantSize)
			}
		})
	}
}