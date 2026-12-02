package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gapwise/api/internal/concept"
)

// mockConceptRepo implements concept.Repository in memory for HTTP handler tests.
type mockConceptRepo struct {
	concepts      map[string]concept.Concept
	prerequisites map[string][]string // conceptID -> list of prereqIDs
}

func newMockConceptRepo() *mockConceptRepo {
	return &mockConceptRepo{
		concepts:      make(map[string]concept.Concept),
		prerequisites: make(map[string][]string),
	}
}

func (m *mockConceptRepo) List(ctx context.Context) ([]concept.Concept, error) {
	var list []concept.Concept
	for _, c := range m.concepts {
		list = append(list, c)
	}
	return list, nil
}

func (m *mockConceptRepo) GetByID(ctx context.Context, id string) (*concept.Concept, error) {
	c, ok := m.concepts[id]
	if !ok {
		return nil, concept.ErrNotFound
	}
	return &c, nil
}

func (m *mockConceptRepo) GetBySlug(ctx context.Context, slug string) (*concept.Concept, error) {
	for _, c := range m.concepts {
		if c.Slug == slug {
			return &c, nil
		}
	}
	return nil, concept.ErrNotFound
}

func (m *mockConceptRepo) GetWithRelations(ctx context.Context, idOrSlug string) (*concept.ConceptWithRelations, error) {
	var target *concept.Concept
	for _, c := range m.concepts {
		if c.ID == idOrSlug || c.Slug == idOrSlug {
			cp := c
			target = &cp
			break
		}
	}
	if target == nil {
		return nil, concept.ErrNotFound
	}

	prereqs, _ := m.GetPrerequisites(ctx, target.ID)
	dependents, _ := m.GetDependents(ctx, target.ID)

	return &concept.ConceptWithRelations{
		Concept:       *target,
		Prerequisites: prereqs,
		Dependents:    dependents,
	}, nil
}

func (m *mockConceptRepo) Create(ctx context.Context, input concept.CreateConceptInput) (*concept.Concept, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	for _, c := range m.concepts {
		if c.Slug == input.Slug {
			return nil, concept.ErrDuplicateSlug
		}
	}
	newID := "concept-" + input.Slug
	c := concept.Concept{
		ID:          newID,
		Name:        input.Name,
		Slug:        input.Slug,
		Description: input.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	m.concepts[newID] = c
	return &c, nil
}

func (m *mockConceptRepo) Update(ctx context.Context, id string, input concept.UpdateConceptInput) (*concept.Concept, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	c, ok := m.concepts[id]
	if !ok {
		return nil, concept.ErrNotFound
	}
	for _, other := range m.concepts {
		if other.ID != id && other.Slug == input.Slug {
			return nil, concept.ErrDuplicateSlug
		}
	}
	c.Name = input.Name
	c.Slug = input.Slug
	c.Description = input.Description
	c.UpdatedAt = time.Now()
	m.concepts[id] = c
	return &c, nil
}

func (m *mockConceptRepo) Delete(ctx context.Context, id string) error {
	if _, ok := m.concepts[id]; !ok {
		return concept.ErrNotFound
	}
	delete(m.concepts, id)
	delete(m.prerequisites, id)
	return nil
}

func (m *mockConceptRepo) GetPrerequisites(ctx context.Context, conceptID string) ([]concept.Concept, error) {
	var list []concept.Concept
	for _, pID := range m.prerequisites[conceptID] {
		if p, ok := m.concepts[pID]; ok {
			list = append(list, p)
		}
	}
	return list, nil
}

func (m *mockConceptRepo) GetDependents(ctx context.Context, conceptID string) ([]concept.Concept, error) {
	var list []concept.Concept
	for cID, pIDs := range m.prerequisites {
		for _, pID := range pIDs {
			if pID == conceptID {
				if c, ok := m.concepts[cID]; ok {
					list = append(list, c)
				}
			}
		}
	}
	return list, nil
}

func (m *mockConceptRepo) GetGraph(ctx context.Context) (*concept.Graph, error) {
	concepts, _ := m.List(ctx)
	var edges []concept.Edge
	for cID, pIDs := range m.prerequisites {
		for _, pID := range pIDs {
			edges = append(edges, concept.Edge{ConceptID: cID, PrerequisiteID: pID})
		}
	}
	return &concept.Graph{Concepts: concepts, Edges: edges}, nil
}

func (m *mockConceptRepo) AddPrerequisite(ctx context.Context, conceptID, prerequisiteID string) error {
	if conceptID == prerequisiteID {
		return concept.ErrSelfPrerequisite
	}
	if _, ok := m.concepts[conceptID]; !ok {
		return concept.ErrNotFound
	}
	if _, ok := m.concepts[prerequisiteID]; !ok {
		return concept.ErrNotFound
	}
	for _, pID := range m.prerequisites[conceptID] {
		if pID == prerequisiteID {
			return concept.ErrDuplicateRelationship
		}
	}

	graph, _ := m.GetGraph(ctx)
	if concept.WouldCreateCycle(graph.Edges, conceptID, prerequisiteID) {
		return concept.ErrCycleDetected
	}

	m.prerequisites[conceptID] = append(m.prerequisites[conceptID], prerequisiteID)
	return nil
}

func (m *mockConceptRepo) RemovePrerequisite(ctx context.Context, conceptID, prerequisiteID string) error {
	pList, ok := m.prerequisites[conceptID]
	if !ok {
		return concept.ErrNotFound
	}
	for i, pID := range pList {
		if pID == prerequisiteID {
			m.prerequisites[conceptID] = append(pList[:i], pList[i+1:]...)
			return nil
		}
	}
	return concept.ErrNotFound
}

// Tests
func TestHealthReturnsServiceStatus(t *testing.T) {
	handler := NewHandler("http://localhost:5173")
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("unexpected Content-Type: %q", got)
	}

	var body healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if body.Status != "ok" || body.Service != "gapwise-api" {
		t.Fatalf("unexpected health response: %+v", body)
	}
}

func TestHealthAllowsConfiguredFrontendOrigin(t *testing.T) {
	const origin = "http://localhost:5173"
	handler := NewHandler(origin)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", origin)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origin {
		t.Fatalf("expected CORS origin %q, got %q", origin, got)
	}
}

func TestCORSPolicy(t *testing.T) {
	const defaultOrigin = "http://localhost:5173"
	handler := NewHandler(defaultOrigin)

	tests := []struct {
		name           string
		method         string
		origin         string
		expectedStatus int
		expectAllow    bool
	}{
		{
			name:           "localhost allowed for GET",
			method:         http.MethodGet,
			origin:         "http://localhost:5173",
			expectedStatus: http.StatusOK,
			expectAllow:    true,
		},
		{
			name:           "127.0.0.1 allowed for GET",
			method:         http.MethodGet,
			origin:         "http://127.0.0.1:5173",
			expectedStatus: http.StatusOK,
			expectAllow:    true,
		},
		{
			name:           "unrelated origin rejected on OPTIONS preflight",
			method:         http.MethodOptions,
			origin:         "http://evil.example.com",
			expectedStatus: http.StatusForbidden,
			expectAllow:    false,
		},
		{
			name:           "unrelated origin denied CORS headers on GET",
			method:         http.MethodGet,
			origin:         "http://evil.example.com",
			expectedStatus: http.StatusOK,
			expectAllow:    false,
		},
		{
			name:           "OPTIONS preflight handled correctly for 127.0.0.1",
			method:         http.MethodOptions,
			origin:         "http://127.0.0.1:5173",
			expectedStatus: http.StatusNoContent,
			expectAllow:    true,
		},
		{
			name:           "OPTIONS preflight handled correctly for localhost",
			method:         http.MethodOptions,
			origin:         "http://localhost:5173",
			expectedStatus: http.StatusNoContent,
			expectAllow:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/health", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tc.expectedStatus {
				t.Fatalf("expected status %d, got %d", tc.expectedStatus, rec.Code)
			}

			allowOrigin := rec.Header().Get("Access-Control-Allow-Origin")
			if tc.expectAllow {
				if allowOrigin != tc.origin {
					t.Fatalf("expected Access-Control-Allow-Origin %q, got %q", tc.origin, allowOrigin)
				}
				if rec.Header().Get("Access-Control-Allow-Methods") == "" {
					t.Fatalf("expected Access-Control-Allow-Methods to be set")
				}
			} else {
				if allowOrigin != "" {
					t.Fatalf("expected no Access-Control-Allow-Origin, got %q", allowOrigin)
				}
			}
		})
	}
}

func TestConceptsCRUD(t *testing.T) {
	repo := newMockConceptRepo()
	handler := NewHandler("http://localhost:5173", repo)

	// 1. Create a concept
	createPayload := `{"name":"Binary Search","slug":"binary-search","description":"Efficient search in sorted arrays."}`
	req := httptest.NewRequest(http.MethodPost, "/api/concepts", bytes.NewBufferString(createPayload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	var created concept.Concept
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode created concept: %v", err)
	}
	if created.Slug != "binary-search" || created.Name != "Binary Search" {
		t.Fatalf("unexpected created concept: %+v", created)
	}

	// 2. Reject duplicate slug
	req = httptest.NewRequest(http.MethodPost, "/api/concepts", bytes.NewBufferString(createPayload))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for duplicate slug, got %d", rec.Code)
	}

	// 3. List concepts
	req = httptest.NewRequest(http.MethodGet, "/api/concepts", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", rec.Code)
	}
	var list []concept.Concept
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list) != 1 {
		t.Fatalf("expected list of 1 concept, got %d", len(list))
	}

	// 4. Get by ID / slug
	req = httptest.NewRequest(http.MethodGet, "/api/concepts/binary-search", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	// 5. Update concept
	updatePayload := `{"name":"Binary Search Updated","slug":"binary-search","description":"Updated description"}`
	req = httptest.NewRequest(http.MethodPut, "/api/concepts/"+created.ID, bytes.NewBufferString(updatePayload))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on update, got %d: %s", rec.Code, rec.Body.String())
	}

	// 6. Delete concept
	req = httptest.NewRequest(http.MethodDelete, "/api/concepts/"+created.ID, nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content on delete, got %d", rec.Code)
	}
}

func TestPrerequisitesAndCycleDetection(t *testing.T) {
	repo := newMockConceptRepo()
	handler := NewHandler("http://localhost:5173", repo)

	// Create 3 concepts: A, B, C
	cA, _ := repo.Create(context.Background(), concept.CreateConceptInput{Name: "Concept A", Slug: "a"})
	cB, _ := repo.Create(context.Background(), concept.CreateConceptInput{Name: "Concept B", Slug: "b"})
	cC, _ := repo.Create(context.Background(), concept.CreateConceptInput{Name: "Concept C", Slug: "c"})

	// 1. Add valid prerequisite: A is prerequisite for B (A -> B)
	payload := `{"prerequisite_id":"` + cA.ID + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/concepts/"+cB.ID+"/prerequisites", bytes.NewBufferString(payload))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created adding A -> B, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Add valid prerequisite: B is prerequisite for C (B -> C)
	payload = `{"prerequisite_id":"` + cB.ID + `"}`
	req = httptest.NewRequest(http.MethodPost, "/api/concepts/"+cC.ID+"/prerequisites", bytes.NewBufferString(payload))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created adding B -> C, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Attempt cycle: C is prerequisite for A (would form A -> B -> C -> A)
	payload = `{"prerequisite_id":"` + cC.ID + `"}`
	req = httptest.NewRequest(http.MethodPost, "/api/concepts/"+cA.ID+"/prerequisites", bytes.NewBufferString(payload))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict attempting cycle C -> A, got %d", rec.Code)
	}

	// 4. Attempt self prerequisite: A is prerequisite for A
	payload = `{"prerequisite_id":"` + cA.ID + `"}`
	req = httptest.NewRequest(http.MethodPost, "/api/concepts/"+cA.ID+"/prerequisites", bytes.NewBufferString(payload))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request attempting self-prerequisite, got %d", rec.Code)
	}

	// 5. Verify graph endpoint
	req = httptest.NewRequest(http.MethodGet, "/api/graph", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK getting graph, got %d", rec.Code)
	}
	var g concept.Graph
	if err := json.Unmarshal(rec.Body.Bytes(), &g); err != nil {
		t.Fatalf("failed to decode graph: %v", err)
	}
	if len(g.Concepts) != 3 || len(g.Edges) != 2 {
		t.Fatalf("expected 3 concepts and 2 edges in graph, got %d concepts, %d edges", len(g.Concepts), len(g.Edges))
	}
}
