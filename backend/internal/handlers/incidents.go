package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"incident-dashboard/internal/models"
	"incident-dashboard/internal/services"

	"github.com/go-chi/chi/v5"
)

// IncidentHandler handles HTTP requests for incidents
type IncidentHandler struct {
	service *services.IncidentService
}

// NewIncidentHandler creates a new IncidentHandler
func NewIncidentHandler(service *services.IncidentService) *IncidentHandler {
	return &IncidentHandler{service: service}
}

// List godoc
// @Summary List incidents
// @Description Retrieve a paginated list of incidents with optional filters
// @Tags incidents
// @Produce json
// @Security BearerAuth
// @Param status query string false "Filter by status (open, investigating, resolved, closed)"
// @Param priority query string false "Filter by priority (urgent, normal)"
// @Param service query string false "Filter by affected service (partial match)"
// @Param severity query string false "Filter by severity (critical, high, medium, low)"
// @Param page query int false "Page number (default: 1)"
// @Param pageSize query int false "Page size (default: 20, max: 100)"
// @Success 200 {object} models.IncidentListResponse "Paginated list of incidents"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/incidents [get]
func (h *IncidentHandler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))

	filters := map[string]interface{}{}
	if status := r.URL.Query().Get("status"); status != "" {
		filters["status"] = status
	}
	if priority := r.URL.Query().Get("priority"); priority != "" {
		filters["priority"] = priority
	}
	if service := r.URL.Query().Get("service"); service != "" {
		filters["service"] = service
	}
	if severity := r.URL.Query().Get("severity"); severity != "" {
		filters["severity"] = severity
	}

	result, err := h.service.List(page, pageSize, filters)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve incidents")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// Create godoc
// @Summary Create incident
// @Description Create a new incident
// @Tags incidents
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateIncidentRequest true "Incident data"
// @Success 201 {object} models.Incident "Created incident"
// @Failure 400 {object} map[string]string "Validation error"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/incidents [post]
func (h *IncidentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateIncidentRequest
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

	incident, err := h.service.Create(&req, user.ID.String())
	if err != nil {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, incident)
}

// Get godoc
// @Summary Get incident
// @Description Retrieve a single incident by ID with linked skills
// @Tags incidents
// @Produce json
// @Security BearerAuth
// @Param id path string true "Incident ID (UUID)"
// @Success 200 {object} map[string]interface{} "Incident with linked skill IDs"
// @Failure 400 {object} map[string]string "Invalid incident ID"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 404 {object} map[string]string "Incident not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/incidents/{id} [get]
func (h *IncidentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	incident, err := h.service.GetByID(id)
	if err != nil {
		if err.Error() == "incident not found" {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Incident not found")
			return
		}
		if err.Error() == "invalid incident ID format" {
			respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid incident ID format")
			return
		}
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve incident")
		return
	}

	// Get linked skills
	skillIDs, err := h.service.GetLinkedSkills(id)
	if err != nil {
		skillIDs = []string{} // Empty slice on error
	}

	response := map[string]interface{}{
		"incident": incident,
		"skill_ids": skillIDs,
	}

	respondJSON(w, http.StatusOK, response)
}

// Update godoc
// @Summary Update incident
// @Description Update an existing incident. Supports status transitions (open → investigating → resolved)
// @Tags incidents
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Incident ID (UUID)"
// @Param request body models.UpdateIncidentRequest true "Incident update data"
// @Success 200 {object} models.Incident "Updated incident"
// @Failure 400 {object} map[string]string "Validation error"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 404 {object} map[string]string "Incident not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/incidents/{id} [put]
func (h *IncidentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req models.UpdateIncidentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	incident, err := h.service.Update(id, &req)
	if err != nil {
		if err.Error() == "incident not found" {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Incident not found")
			return
		}
		if err.Error() == "invalid incident ID format" {
			respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid incident ID format")
			return
		}
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, incident)
}

// Delete godoc
// @Summary Delete incident
// @Description Delete an incident by ID
// @Tags incidents
// @Security BearerAuth
// @Param id path string true "Incident ID (UUID)"
// @Success 204 "No content"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 404 {object} map[string]string "Incident not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/incidents/{id} [delete]
func (h *IncidentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.service.Delete(id)
	if err != nil {
		if err.Error() == "incident not found" || err.Error() == "invalid incident ID format" {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Incident not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete incident")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// LinkSkill godoc
// @Summary Link skill to incident
// @Description Link a skill to an incident for knowledge management
// @Tags incidents
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Incident ID (UUID)"
// @Param request body LinkSkillRequest true "Skill link request"
// @Success 201 {object} map[string]string "Skill linked successfully"
// @Failure 400 {object} map[string]string "Validation error or invalid IDs"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 404 {object} map[string]string "Incident or skill not found"
// @Failure 409 {object} map[string]string "Skill already linked"
// @Router /api/incidents/{id}/skills [post]
func (h *IncidentHandler) LinkSkill(w http.ResponseWriter, r *http.Request) {
	incidentID := chi.URLParam(r, "id")

	var req models.LinkSkillRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	if req.SkillID == "" {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "skill_id is required")
		return
	}

	err := h.service.LinkSkill(incidentID, req.SkillID)
	if err != nil {
		if err.Error() == "incident not found" || err.Error() == "invalid incident ID format" {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Incident or skill not found")
			return
		}
		if err.Error() == "resource conflict" {
			respondError(w, http.StatusConflict, "CONFLICT", "Skill is already linked to this incident")
			return
		}
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]string{"message": "Skill linked"})
}

// UnlinkSkill godoc
// @Summary Unlink skill from incident
// @Description Remove a skill link from an incident
// @Tags incidents
// @Security BearerAuth
// @Param id path string true "Incident ID (UUID)"
// @Param skillID path string true "Skill ID (UUID)"
// @Success 204 "No content"
// @Failure 401 {object} map[string]string "Not authenticated"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/incidents/{id}/skills/{skillID} [delete]
func (h *IncidentHandler) UnlinkSkill(w http.ResponseWriter, r *http.Request) {
	incidentID := chi.URLParam(r, "id")
	skillID := chi.URLParam(r, "skillID")

	err := h.service.UnlinkSkill(incidentID, skillID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to unlink skill")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// LinkSkillRequest represents the request to link a skill to an incident
// @Description Request body for linking a skill to an incident
type LinkSkillRequest struct {
	SkillID string `json:"skill_id" example:"550e8400-e29b-41d4-a716-446655440000"`
}