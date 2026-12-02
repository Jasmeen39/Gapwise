import React, { useState } from 'react';
import type { Concept } from '../types';

interface ConceptListProps {
  concepts: Concept[];
  selectedConceptId: string | null;
  onSelectConcept: (id: string) => void;
  onOpenCreateModal: () => void;
}

export const ConceptList: React.FC<ConceptListProps> = ({
  concepts,
  selectedConceptId,
  onSelectConcept,
  onOpenCreateModal,
}) => {
  const [filter, setFilter] = useState('');

  const filtered = concepts.filter(
    (c) =>
      c.name.toLowerCase().includes(filter.toLowerCase()) ||
      c.slug.toLowerCase().includes(filter.toLowerCase())
  );

  return (
    <div className="concept-list-panel">
      <div className="list-controls">
        <input
          type="search"
          placeholder="Search concepts by name or slug..."
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
          className="search-input"
        />
        <button type="button" className="btn-primary" onClick={onOpenCreateModal}>
          + New Concept
        </button>
      </div>

      <div className="concepts-scroll-list">
        {filtered.length === 0 ? (
          <div className="list-empty">
            <p>{filter ? 'No concepts match your search.' : 'No concepts available.'}</p>
          </div>
        ) : (
          filtered.map((c) => {
            const isSelected = c.id === selectedConceptId;
            return (
              <button
                key={c.id}
                type="button"
                className={`concept-item-card ${isSelected ? 'selected' : ''}`}
                onClick={() => onSelectConcept(c.id)}
              >
                <div className="item-header">
                  <strong>{c.name}</strong>
                  <span className="item-slug">{c.slug}</span>
                </div>
                <p className="item-desc">
                  {c.description
                    ? c.description.length > 90
                      ? `${c.description.slice(0, 90)}…`
                      : c.description
                    : 'No description.'}
                </p>
              </button>
            );
          })
        )}
      </div>
    </div>
  );
};
