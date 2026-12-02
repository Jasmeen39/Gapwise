import React, { useState } from 'react';
import type { Concept, ConceptWithRelations } from '../types';

interface ConceptDetailProps {
  concept: ConceptWithRelations;
  allConcepts: Concept[];
  onSelectConcept: (id: string) => void;
  onAddPrerequisite: (conceptId: string, prerequisiteId: string) => Promise<void>;
  onRemovePrerequisite: (conceptId: string, prerequisiteId: string) => Promise<void>;
  onDeleteConcept: (id: string) => Promise<void>;
}

export const ConceptDetail: React.FC<ConceptDetailProps> = ({
  concept,
  allConcepts,
  onSelectConcept,
  onAddPrerequisite,
  onRemovePrerequisite,
  onDeleteConcept,
}) => {
  const [selectedPrereqId, setSelectedPrereqId] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);

  // Available options for prerequisites (exclude self and already added prerequisites)
  const existingPrereqIds = new Set(concept.prerequisites.map((p) => p.id));
  const availablePrereqs = allConcepts.filter(
    (c) => c.id !== concept.id && !existingPrereqIds.has(c.id)
  );

  const handleAdd = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedPrereqId) return;
    setIsSubmitting(true);
    setActionError(null);
    try {
      await onAddPrerequisite(concept.id, selectedPrereqId);
      setSelectedPrereqId('');
    } catch (err) {
      setActionError(err instanceof Error ? err.message : 'Failed to add prerequisite');
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleRemove = async (prereqId: string) => {
    if (!confirm('Remove this prerequisite relationship?')) return;
    setIsSubmitting(true);
    setActionError(null);
    try {
      await onRemovePrerequisite(concept.id, prereqId);
    } catch (err) {
      setActionError(err instanceof Error ? err.message : 'Failed to remove prerequisite');
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleDelete = async () => {
    if (!confirm(`Are you sure you want to delete "${concept.name}"? This will cascade-delete its relationships.`)) {
      return;
    }
    setIsSubmitting(true);
    setActionError(null);
    try {
      await onDeleteConcept(concept.id);
    } catch (err) {
      setActionError(err instanceof Error ? err.message : 'Failed to delete concept');
      setIsSubmitting(false);
    }
  };

  return (
    <article className="concept-detail-card" aria-labelledby="detail-concept-title">
      <div className="detail-header">
        <div>
          <span className="eyebrow">CONCEPT INSPECTION</span>
          <h2 id="detail-concept-title">{concept.name}</h2>
          <code className="detail-slug">slug: {concept.slug}</code>
        </div>
        <button
          type="button"
          className="btn-danger"
          onClick={handleDelete}
          disabled={isSubmitting}
          title="Delete concept"
        >
          Delete
        </button>
      </div>

      <p className="detail-description">{concept.description || 'No description provided.'}</p>

      {actionError && (
        <div className="action-error-banner" role="alert">
          <strong>Action Failed:</strong> {actionError}
        </div>
      )}

      <div className="relations-grid">
        {/* Prerequisites Section */}
        <div className="relation-panel">
          <div className="relation-panel-title">
            <h4>Prerequisites ({concept.prerequisites.length})</h4>
            <small>Must learn first</small>
          </div>

          {concept.prerequisites.length === 0 ? (
            <p className="relation-empty">No prerequisites (Foundational concept)</p>
          ) : (
            <ul className="relation-list">
              {concept.prerequisites.map((p) => (
                <li key={p.id} className="relation-item">
                  <button
                    type="button"
                    className="relation-pill"
                    onClick={() => onSelectConcept(p.id)}
                  >
                    <span>{p.name}</span>
                    <small>({p.slug})</small>
                  </button>
                  <button
                    type="button"
                    className="btn-icon-remove"
                    title="Remove prerequisite"
                    onClick={() => handleRemove(p.id)}
                    disabled={isSubmitting}
                  >
                    ✕
                  </button>
                </li>
              ))}
            </ul>
          )}

          {/* Add Prerequisite Form */}
          <form onSubmit={handleAdd} className="add-relation-form">
            <select
              value={selectedPrereqId}
              onChange={(e) => setSelectedPrereqId(e.target.value)}
              disabled={isSubmitting || availablePrereqs.length === 0}
            >
              <option value="">+ Add Prerequisite...</option>
              {availablePrereqs.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name} ({c.slug})
                </option>
              ))}
            </select>
            <button
              type="submit"
              className="btn-secondary"
              disabled={isSubmitting || !selectedPrereqId}
            >
              Add
            </button>
          </form>
        </div>

        {/* Dependents Section */}
        <div className="relation-panel">
          <div className="relation-panel-title">
            <h4>Dependents ({concept.dependents.length})</h4>
            <small>Requires this concept</small>
          </div>

          {concept.dependents.length === 0 ? (
            <p className="relation-empty">No downstream concepts depend on this yet</p>
          ) : (
            <ul className="relation-list">
              {concept.dependents.map((d) => (
                <li key={d.id} className="relation-item">
                  <button
                    type="button"
                    className="relation-pill"
                    onClick={() => onSelectConcept(d.id)}
                  >
                    <span>{d.name}</span>
                    <small>({d.slug})</small>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>

      <div className="detail-meta">
        <span>ID: <code>{concept.id}</code></span>
        <span>Updated: {new Date(concept.updated_at).toLocaleDateString()}</span>
      </div>
    </article>
  );
};
