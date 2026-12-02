import React, { useState } from 'react';
import type { CreateConceptInput } from '../types';

interface CreateConceptModalProps {
  isOpen: boolean;
  onClose: () => void;
  onCreate: (input: CreateConceptInput) => Promise<void>;
}

export const CreateConceptModal: React.FC<CreateConceptModalProps> = ({
  isOpen,
  onClose,
  onCreate,
}) => {
  const [name, setName] = useState('');
  const [slug, setSlug] = useState('');
  const [description, setDescription] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  if (!isOpen) return null;

  const handleNameChange = (val: string) => {
    setName(val);
    // Auto-generate slug from name if slug hasn't been manually edited yet
    const autoSlug = val
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9\s-]/g, '')
      .replace(/\s+/g, '-');
    setSlug(autoSlug);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);

    if (!name.trim() || !slug.trim()) {
      setError('Name and slug are required.');
      return;
    }

    setIsSubmitting(true);
    try {
      await onCreate({
        name: name.trim(),
        slug: slug.trim().toLowerCase(),
        description: description.trim(),
      });
      setName('');
      setSlug('');
      setDescription('');
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create concept');
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-dialog" onClick={(e) => e.stopPropagation()} role="dialog" aria-labelledby="modal-title">
        <div className="modal-header">
          <h3 id="modal-title">Create New Concept</h3>
          <button type="button" className="btn-close" onClick={onClose}>✕</button>
        </div>

        {error && (
          <div className="action-error-banner" role="alert">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="modal-form">
          <label>
            <span>Concept Name *</span>
            <input
              type="text"
              placeholder="e.g. Dynamic Programming"
              value={name}
              onChange={(e) => handleNameChange(e.target.value)}
              required
              autoFocus
            />
          </label>

          <label>
            <span>Unique Slug *</span>
            <input
              type="text"
              placeholder="e.g. dynamic-programming"
              value={slug}
              onChange={(e) => setSlug(e.target.value)}
              required
            />
            <small>Used for URL paths and unique identification</small>
          </label>

          <label>
            <span>Description</span>
            <textarea
              rows={3}
              placeholder="Explain this concept in plain English..."
              value={description}
              onChange={(e) => setDescription(e.target.value)}
            />
          </label>

          <div className="modal-actions">
            <button type="button" className="btn-secondary" onClick={onClose} disabled={isSubmitting}>
              Cancel
            </button>
            <button type="submit" className="btn-primary" disabled={isSubmitting}>
              {isSubmitting ? 'Creating...' : 'Create Concept'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
