import type { Concept, ConceptWithRelations, CreateConceptInput, GraphData } from './types';

const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080').replace(/\/$/, '');

async function fetchJSON<T>(endpoint: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      Accept: 'application/json',
      ...options?.headers,
    },
  });

  if (!response.ok) {
    let errorMsg = `HTTP ${response.status}`;
    try {
      const body = (await response.json()) as { error?: string };
      if (body.error) errorMsg = body.error;
    } catch {
      // Use fallback error message
    }
    throw new Error(errorMsg);
  }

  if (response.status === 204) {
    return {} as T;
  }

  return (await response.json()) as T;
}

export const api = {
  checkHealth: () => fetchJSON<{ status: string; service: string }>('/health'),
  listConcepts: () => fetchJSON<Concept[]>('/api/concepts'),
  getConcept: (idOrSlug: string) => fetchJSON<ConceptWithRelations>(`/api/concepts/${encodeURIComponent(idOrSlug)}`),
  createConcept: (input: CreateConceptInput) =>
    fetchJSON<Concept>('/api/concepts', {
      method: 'POST',
      body: JSON.stringify(input),
    }),
  deleteConcept: (id: string) =>
    fetchJSON<void>(`/api/concepts/${encodeURIComponent(id)}`, {
      method: 'DELETE',
    }),
  getGraph: () => fetchJSON<GraphData>('/api/graph'),
  addPrerequisite: (conceptId: string, prerequisiteId: string) =>
    fetchJSON<{ status: string }>(`/api/concepts/${encodeURIComponent(conceptId)}/prerequisites`, {
      method: 'POST',
      body: JSON.stringify({ prerequisite_id: prerequisiteId }),
    }),
  removePrerequisite: (conceptId: string, prerequisiteId: string) =>
    fetchJSON<void>(
      `/api/concepts/${encodeURIComponent(conceptId)}/prerequisites/${encodeURIComponent(prerequisiteId)}`,
      {
        method: 'DELETE',
      }
    ),
};
