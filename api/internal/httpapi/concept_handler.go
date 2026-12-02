package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"gapwise/api/internal/concept"
)

type conceptHandler struct {
	repo concept.Repository
}

func newConceptHandler(repo concept.Repository) *conceptHandler {
	return &conceptHandler{repo: repo}
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

// GET /api/concepts
func (h *conceptHandler) list(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	concepts, err := h.repo.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, concepts)
}

// GET /api/concepts/{id}
func (h *conceptHandler) get(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing concept id")
		return
	}

	c, err := h.repo.GetWithRelations(r.Context(), id)
	if err != nil {
		if errors.Is(err, concept.ErrNotFound) {
			writeError(w, http.StatusNotFound, "concept not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, c)
}

// POST /api/concepts
func (h *conceptHandler) create(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	var input concept.CreateConceptInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: expected valid JSON")
		return
	}

	created, err := h.repo.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, concept.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, concept.ErrDuplicateSlug) {
			writeError(w, http.StatusConflict, "a concept with this slug already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

// PUT /api/concepts/{id}
func (h *conceptHandler) update(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing concept id")
		return
	}

	var input concept.UpdateConceptInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: expected valid JSON")
		return
	}

	updated, err := h.repo.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, concept.ErrNotFound) {
			writeError(w, http.StatusNotFound, "concept not found")
			return
		}
		if errors.Is(err, concept.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, concept.ErrDuplicateSlug) {
			writeError(w, http.StatusConflict, "a concept with this slug already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

// DELETE /api/concepts/{id}
func (h *conceptHandler) delete(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "missing concept id")
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, concept.ErrNotFound) {
			writeError(w, http.StatusNotFound, "concept not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GET /api/concepts/{id}/prerequisites
func (h *conceptHandler) getPrerequisites(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	id := r.PathValue("id")
	prereqs, err := h.repo.GetPrerequisites(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, prereqs)
}

// GET /api/concepts/{id}/dependents
func (h *conceptHandler) getDependents(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	id := r.PathValue("id")
	dependents, err := h.repo.GetDependents(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, dependents)
}

// GET /api/graph
func (h *conceptHandler) getGraph(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	graph, err := h.repo.GetGraph(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, graph)
}

type addPrerequisiteRequest struct {
	PrerequisiteID string `json:"prerequisite_id"`
}

// POST /api/concepts/{id}/prerequisites
func (h *conceptHandler) addPrerequisite(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	conceptID := r.PathValue("id")
	if conceptID == "" {
		writeError(w, http.StatusBadRequest, "missing concept id")
		return
	}

	var req addPrerequisiteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: expected JSON with prerequisite_id")
		return
	}

	if req.PrerequisiteID == "" {
		writeError(w, http.StatusBadRequest, "prerequisite_id must not be empty")
		return
	}

	err := h.repo.AddPrerequisite(r.Context(), conceptID, req.PrerequisiteID)
	if err != nil {
		if errors.Is(err, concept.ErrSelfPrerequisite) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, concept.ErrCycleDetected) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, concept.ErrDuplicateRelationship) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, concept.ErrNotFound) {
			writeError(w, http.StatusNotFound, "one of the concepts was not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"status":          "created",
		"concept_id":      conceptID,
		"prerequisite_id": req.PrerequisiteID,
	})
}

// DELETE /api/concepts/{id}/prerequisites/{prereqId}
func (h *conceptHandler) removePrerequisite(w http.ResponseWriter, r *http.Request) {
	if h.repo == nil {
		writeError(w, http.StatusServiceUnavailable, "database not configured")
		return
	}

	conceptID := r.PathValue("id")
	prereqID := r.PathValue("prereqId")

	if conceptID == "" || prereqID == "" {
		writeError(w, http.StatusBadRequest, "missing concept or prerequisite id")
		return
	}

	if err := h.repo.RemovePrerequisite(r.Context(), conceptID, prereqID); err != nil {
		if errors.Is(err, concept.ErrNotFound) {
			writeError(w, http.StatusNotFound, "prerequisite relationship not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
