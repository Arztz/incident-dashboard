package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"incident-dashboard/internal/models"
	"incident-dashboard/internal/services"

	"github.com/go-chi/chi/v5"
)

// SkillHandler handles HTTP requests for skills
type SkillHandler struct {
	service *services.SkillService
}

// NewSkillHandler creates a new SkillHandler
func NewSkillHandler(service *services.SkillService) *SkillHandler {
	return &SkillHandler{service: service}
}

// List godoc
// @Summary List skills
// @Description Retrieve a paginated list of skills with optional filters
// @Tags skills
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number (default: 1)"
// @Param pageSize query int false "Page size (default: 20, max: 100)"
// @Param category query string false "Filter by category"
// @Param tags query string false "Filter by tags (comma-separated)"
// @Param query query string false "Full-text search query"
// @Success 200 {object} models.SkillListResponse "Paginated list of skills"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/skills [get]
func (h *SkillHandler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))

	filters := map[string]interface{}{}

	// Category filter
	if category := r.URL.Query().Get("category"); category != "" {
		filters["category"] = category
	}

	// Tags filter (single tag or comma-separated)
	if tags := r.URL.Query().Get("tags"); tags != "" {
		tagList := parseTagsParam(tags)
		if len(tagList) > 0 {
			filters["tags"] = tagList
		}
	}

	// Query filter for full-text search within skills
	if query := r.URL.Query().Get("query"); query != "" {
		filters["query"] = query
	}

	result, err := h.service.List(r.Context(), page, pageSize, filters)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve skills")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// Create godoc
// @Summary Create skill
// @Description Create a new skill (title must be unique per BR-006)
// @Tags skills
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateSkillRequest true "Skill data"
// @Success 201 {object} models.Skill "Created skill"
// @Failure 400 {object} map[string]string "Validation error"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 409 {object} map[string]string "Skill with same title already exists"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/skills [post]
func (h *SkillHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateSkillRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	// Get user from context (set by auth middleware)
	user, ok := r.Context().Value("user").(*models.User)
	if !ok || user == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Not authenticated")
		return
	}

	skill, err := h.service.Create(r.Context(), &req, user.ID.String())
	if err != nil {
		// Check if it's a validation error
		if _, ok := err.(*models.ValidationError); ok {
			respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		// Check if it's a duplicate title error
		if strings.Contains(err.Error(), "already exists") {
			respondError(w, http.StatusConflict, "CONFLICT", err.Error())
			return
		}
		respondError(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, skill)
}

// Get godoc
// @Summary Get skill
// @Description Retrieve a single skill by ID
// @Tags skills
// @Produce json
// @Security BearerAuth
// @Param id path string true "Skill ID (UUID)"
// @Success 200 {object} models.Skill "Skill details"
// @Failure 400 {object} map[string]string "Invalid skill ID"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 404 {object} map[string]string "Skill not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/skills/{id} [get]
func (h *SkillHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	skill, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") && strings.Contains(err.Error(), "format") {
			respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid skill ID format")
			return
		}
		if err == models.ErrNotFound || strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Skill not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve skill")
		return
	}

	respondJSON(w, http.StatusOK, skill)
}

// Update godoc
// @Summary Update skill
// @Description Update an existing skill (title uniqueness enforced per BR-006)
// @Tags skills
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Skill ID (UUID)"
// @Param request body models.UpdateSkillRequest true "Skill update data"
// @Success 200 {object} models.Skill "Updated skill"
// @Failure 400 {object} map[string]string "Validation error"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 404 {object} map[string]string "Skill not found"
// @Failure 409 {object} map[string]string "Skill with same title already exists"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/skills/{id} [put]
func (h *SkillHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req models.UpdateSkillRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	skill, err := h.service.Update(r.Context(), id, &req)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") && strings.Contains(err.Error(), "format") {
			respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid skill ID format")
			return
		}
		if err == models.ErrNotFound || strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Skill not found")
			return
		}
		if strings.Contains(err.Error(), "already exists") {
			respondError(w, http.StatusConflict, "CONFLICT", err.Error())
			return
		}
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, skill)
}

// Delete godoc
// @Summary Delete skill
// @Description Delete a skill by ID
// @Tags skills
// @Security BearerAuth
// @Param id path string true "Skill ID (UUID)"
// @Success 204 "No content"
// @Failure 400 {object} map[string]string "Invalid skill ID"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 404 {object} map[string]string "Skill not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/skills/{id} [delete]
func (h *SkillHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.service.Delete(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") && strings.Contains(err.Error(), "format") {
			respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid skill ID format")
			return
		}
		if err == models.ErrNotFound || strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Skill not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete skill")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetIncidents godoc
// @Summary Get incidents for skill
// @Description Retrieve all incidents linked to a specific skill
// @Tags skills
// @Produce json
// @Security BearerAuth
// @Param id path string true "Skill ID (UUID)"
// @Success 200 {object} map[string]interface{} "List of linked incidents"
// @Failure 400 {object} map[string]string "Invalid skill ID"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 404 {object} map[string]string "Skill not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/skills/{id}/incidents [get]
func (h *SkillHandler) GetIncidents(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	incidents, err := h.service.GetLinkedIncidents(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") && strings.Contains(err.Error(), "format") {
			respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid skill ID format")
			return
		}
		if err == models.ErrNotFound || strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Skill not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve linked incidents")
		return
	}

	response := map[string]interface{}{
		"skill_id":  id,
		"incidents": incidents,
		"total":     len(incidents),
	}

	respondJSON(w, http.StatusOK, response)
}

// CreateFromIncident godoc
// @Summary Create skill from incident
// @Description Create a new skill from a resolved incident (per BR-004)
// @Tags skills
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Incident ID (UUID)"
// @Success 201 {object} models.Skill "Created skill"
// @Failure 400 {object} map[string]string "Invalid incident ID or validation error"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 404 {object} map[string]string "Incident not found"
// @Failure 409 {object} map[string]string "Skill with generated title already exists"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/skills/from-incident/{id} [post]
func (h *SkillHandler) CreateFromIncident(w http.ResponseWriter, r *http.Request) {
	incidentID := chi.URLParam(r, "id")

	// Get user from context (set by auth middleware)
	user, ok := r.Context().Value("user").(*models.User)
	if !ok || user == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Not authenticated")
		return
	}

	skill, err := h.service.CreateFromIncident(r.Context(), incidentID, user.ID.String())
	if err != nil {
		if strings.Contains(err.Error(), "invalid") {
			respondError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
			return
		}
		if err == models.ErrNotFound || strings.Contains(err.Error(), "incident not found") {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Incident not found")
			return
		}
		if strings.Contains(err.Error(), "already exists") {
			respondError(w, http.StatusConflict, "CONFLICT", err.Error())
			return
		}
		respondError(w, http.StatusBadRequest, "CREATE_FAILED", err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, skill)
}

// parseTagsParam parses comma-separated tags parameter
func parseTagsParam(tags string) []string {
	if tags == "" {
		return nil
	}
	
	parts := strings.Split(tags, ",")
	result := make([]string, 0, len(parts))
	
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	
	return result
}