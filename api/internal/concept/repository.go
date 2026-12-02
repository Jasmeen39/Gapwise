package concept

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Repository defines data access operations for Concepts and Prerequisite graph edges.
type Repository interface {
	List(ctx context.Context) ([]Concept, error)
	GetByID(ctx context.Context, id string) (*Concept, error)
	GetBySlug(ctx context.Context, slug string) (*Concept, error)
	GetWithRelations(ctx context.Context, idOrSlug string) (*ConceptWithRelations, error)
	Create(ctx context.Context, input CreateConceptInput) (*Concept, error)
	Update(ctx context.Context, id string, input UpdateConceptInput) (*Concept, error)
	Delete(ctx context.Context, id string) error
	GetPrerequisites(ctx context.Context, conceptID string) ([]Concept, error)
	GetDependents(ctx context.Context, conceptID string) ([]Concept, error)
	GetGraph(ctx context.Context) (*Graph, error)
	AddPrerequisite(ctx context.Context, conceptID, prerequisiteID string) error
	RemovePrerequisite(ctx context.Context, conceptID, prerequisiteID string) error
}

type postgresRepository struct {
	db *sql.DB
}

// NewRepository creates a new Concept repository backed by PostgreSQL.
func NewRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) List(ctx context.Context) ([]Concept, error) {
	const query = `
		SELECT id, name, slug, description, created_at, updated_at
		FROM concepts
		ORDER BY name ASC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list concepts: %w", err)
	}
	defer rows.Close()

	var concepts []Concept
	for rows.Next() {
		var c Concept
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan concept: %w", err)
		}
		concepts = append(concepts, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate concepts: %w", err)
	}

	if concepts == nil {
		concepts = []Concept{}
	}
	return concepts, nil
}

func (r *postgresRepository) GetByID(ctx context.Context, id string) (*Concept, error) {
	const query = `
		SELECT id, name, slug, description, created_at, updated_at
		FROM concepts
		WHERE id::text = $1;
	`
	var c Concept
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get concept by id: %w", err)
	}
	return &c, nil
}

func (r *postgresRepository) GetBySlug(ctx context.Context, slug string) (*Concept, error) {
	const query = `
		SELECT id, name, slug, description, created_at, updated_at
		FROM concepts
		WHERE slug = $1;
	`
	var c Concept
	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get concept by slug: %w", err)
	}
	return &c, nil
}

func (r *postgresRepository) GetWithRelations(ctx context.Context, idOrSlug string) (*ConceptWithRelations, error) {
	const query = `
		SELECT id, name, slug, description, created_at, updated_at
		FROM concepts
		WHERE id::text = $1 OR slug = $1;
	`
	var c Concept
	err := r.db.QueryRowContext(ctx, query, idOrSlug).Scan(
		&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get concept: %w", err)
	}

	prereqs, err := r.GetPrerequisites(ctx, c.ID)
	if err != nil {
		return nil, err
	}

	dependents, err := r.GetDependents(ctx, c.ID)
	if err != nil {
		return nil, err
	}

	return &ConceptWithRelations{
		Concept:       c,
		Prerequisites: prereqs,
		Dependents:    dependents,
	}, nil
}

func (r *postgresRepository) Create(ctx context.Context, input CreateConceptInput) (*Concept, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	const query = `
		INSERT INTO concepts (name, slug, description)
		VALUES ($1, $2, $3)
		RETURNING id, name, slug, description, created_at, updated_at;
	`
	var c Concept
	err := r.db.QueryRowContext(ctx, query, input.Name, input.Slug, input.Description).Scan(
		&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "concepts_slug_key") {
			return nil, ErrDuplicateSlug
		}
		return nil, fmt.Errorf("create concept: %w", err)
	}
	return &c, nil
}

func (r *postgresRepository) Update(ctx context.Context, id string, input UpdateConceptInput) (*Concept, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	const query = `
		UPDATE concepts
		SET name = $1, slug = $2, description = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id::text = $4
		RETURNING id, name, slug, description, created_at, updated_at;
	`
	var c Concept
	err := r.db.QueryRowContext(ctx, query, input.Name, input.Slug, input.Description, id).Scan(
		&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "concepts_slug_key") {
			return nil, ErrDuplicateSlug
		}
		return nil, fmt.Errorf("update concept: %w", err)
	}
	return &c, nil
}

func (r *postgresRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM concepts WHERE id::text = $1;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete concept: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *postgresRepository) GetPrerequisites(ctx context.Context, conceptID string) ([]Concept, error) {
	const query = `
		SELECT c.id, c.name, c.slug, c.description, c.created_at, c.updated_at
		FROM concepts c
		JOIN concept_prerequisites cp ON cp.prerequisite_id = c.id
		WHERE cp.concept_id::text = $1
		ORDER BY c.name ASC;
	`
	rows, err := r.db.QueryContext(ctx, query, conceptID)
	if err != nil {
		return nil, fmt.Errorf("get prerequisites: %w", err)
	}
	defer rows.Close()

	var prereqs []Concept
	for rows.Next() {
		var c Concept
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan prerequisite: %w", err)
		}
		prereqs = append(prereqs, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate prerequisites: %w", err)
	}
	if prereqs == nil {
		prereqs = []Concept{}
	}
	return prereqs, nil
}

func (r *postgresRepository) GetDependents(ctx context.Context, conceptID string) ([]Concept, error) {
	const query = `
		SELECT c.id, c.name, c.slug, c.description, c.created_at, c.updated_at
		FROM concepts c
		JOIN concept_prerequisites cp ON cp.concept_id = c.id
		WHERE cp.prerequisite_id::text = $1
		ORDER BY c.name ASC;
	`
	rows, err := r.db.QueryContext(ctx, query, conceptID)
	if err != nil {
		return nil, fmt.Errorf("get dependents: %w", err)
	}
	defer rows.Close()

	var dependents []Concept
	for rows.Next() {
		var c Concept
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan dependent: %w", err)
		}
		dependents = append(dependents, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate dependents: %w", err)
	}
	if dependents == nil {
		dependents = []Concept{}
	}
	return dependents, nil
}

func (r *postgresRepository) GetGraph(ctx context.Context) (*Graph, error) {
	concepts, err := r.List(ctx)
	if err != nil {
		return nil, err
	}

	const query = `SELECT concept_id::text, prerequisite_id::text FROM concept_prerequisites;`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get graph edges: %w", err)
	}
	defer rows.Close()

	var edges []Edge
	for rows.Next() {
		var e Edge
		if err := rows.Scan(&e.ConceptID, &e.PrerequisiteID); err != nil {
			return nil, fmt.Errorf("scan edge: %w", err)
		}
		edges = append(edges, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate edges: %w", err)
	}
	if edges == nil {
		edges = []Edge{}
	}

	return &Graph{
		Concepts: concepts,
		Edges:    edges,
	}, nil
}

func (r *postgresRepository) AddPrerequisite(ctx context.Context, conceptID, prerequisiteID string) error {
	conceptID = strings.TrimSpace(conceptID)
	prerequisiteID = strings.TrimSpace(prerequisiteID)

	if conceptID == "" || prerequisiteID == "" {
		return ErrInvalidInput
	}
	if conceptID == prerequisiteID {
		return ErrSelfPrerequisite
	}

	// 1. Verify both concepts exist
	if _, err := r.GetByID(ctx, conceptID); err != nil {
		return fmt.Errorf("concept: %w", err)
	}
	if _, err := r.GetByID(ctx, prerequisiteID); err != nil {
		return fmt.Errorf("prerequisite: %w", err)
	}

	// 2. Fetch all existing graph edges to test for cycles
	const edgesQuery = `SELECT concept_id::text, prerequisite_id::text FROM concept_prerequisites;`
	rows, err := r.db.QueryContext(ctx, edgesQuery)
	if err != nil {
		return fmt.Errorf("fetch edges for cycle check: %w", err)
	}
	defer rows.Close()

	var existingEdges []Edge
	for rows.Next() {
		var e Edge
		if err := rows.Scan(&e.ConceptID, &e.PrerequisiteID); err != nil {
			return fmt.Errorf("scan edge for cycle check: %w", err)
		}
		// If the relationship already exists, return ErrDuplicateRelationship
		if e.ConceptID == conceptID && e.PrerequisiteID == prerequisiteID {
			return ErrDuplicateRelationship
		}
		existingEdges = append(existingEdges, e)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate edges for cycle check: %w", err)
	}

	// 3. Cycle prevention check
	if WouldCreateCycle(existingEdges, conceptID, prerequisiteID) {
		return ErrCycleDetected
	}

	// 4. Insert relationship
	const insertQuery = `
		INSERT INTO concept_prerequisites (concept_id, prerequisite_id)
		VALUES ($1, $2);
	`
	if _, err := r.db.ExecContext(ctx, insertQuery, conceptID, prerequisiteID); err != nil {
		if strings.Contains(err.Error(), "chk_no_self_prerequisite") {
			return ErrSelfPrerequisite
		}
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "concept_prerequisites_pkey") {
			return ErrDuplicateRelationship
		}
		return fmt.Errorf("insert prerequisite edge: %w", err)
	}

	return nil
}

func (r *postgresRepository) RemovePrerequisite(ctx context.Context, conceptID, prerequisiteID string) error {
	const query = `
		DELETE FROM concept_prerequisites
		WHERE concept_id::text = $1 AND prerequisite_id::text = $2;
	`
	res, err := r.db.ExecContext(ctx, query, conceptID, prerequisiteID)
	if err != nil {
		return fmt.Errorf("remove prerequisite: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("remove prerequisite rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
