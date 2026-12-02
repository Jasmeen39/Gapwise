package concept

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrNotFound              = errors.New("concept not found")
	ErrDuplicateSlug         = errors.New("concept with this slug already exists")
	ErrSelfPrerequisite      = errors.New("a concept cannot be a prerequisite of itself")
	ErrCycleDetected         = errors.New("adding this prerequisite would create a cycle in the prerequisite graph")
	ErrDuplicateRelationship = errors.New("prerequisite relationship already exists")
	ErrInvalidInput          = errors.New("invalid input: name and slug must not be empty")
)

// Concept represents a single Data Structure or Algorithm learning topic.
type Concept struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ConceptWithRelations includes a concept together with its immediate prerequisites and dependents.
type ConceptWithRelations struct {
	Concept
	Prerequisites []Concept `json:"prerequisites"`
	Dependents    []Concept `json:"dependents"`
}

// Edge represents a directed relationship: PrerequisiteID -> ConceptID.
// In other words, PrerequisiteID must be learned before ConceptID.
type Edge struct {
	ConceptID      string `json:"concept_id"`      // The target (dependent) concept
	PrerequisiteID string `json:"prerequisite_id"` // The source (prerequisite) concept
}

// Graph represents the entire concept network of nodes and directed edges.
type Graph struct {
	Concepts []Concept `json:"concepts"`
	Edges    []Edge    `json:"edges"`
}

// CreateConceptInput contains fields required to create a new concept.
type CreateConceptInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

// Validate ensures input values meet minimum domain requirements.
func (in *CreateConceptInput) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	in.Slug = strings.TrimSpace(strings.ToLower(in.Slug))
	in.Description = strings.TrimSpace(in.Description)

	if in.Name == "" || in.Slug == "" {
		return ErrInvalidInput
	}
	return nil
}

// UpdateConceptInput contains fields that can be updated on an existing concept.
type UpdateConceptInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

// Validate ensures input values meet minimum domain requirements.
func (in *UpdateConceptInput) Validate() error {
	in.Name = strings.TrimSpace(in.Name)
	in.Slug = strings.TrimSpace(strings.ToLower(in.Slug))
	in.Description = strings.TrimSpace(in.Description)

	if in.Name == "" || in.Slug == "" {
		return ErrInvalidInput
	}
	return nil
}
