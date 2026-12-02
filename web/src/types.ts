export type Concept = {
  id: string;
  name: string;
  slug: string;
  description: string;
  created_at: string;
  updated_at: string;
};

export type ConceptWithRelations = Concept & {
  prerequisites: Concept[];
  dependents: Concept[];
};

export type Edge = {
  concept_id: string;
  prerequisite_id: string;
};

export type GraphData = {
  concepts: Concept[];
  edges: Edge[];
};

export type CreateConceptInput = {
  name: string;
  slug: string;
  description: string;
};
