import React, { useMemo } from 'react';
import type { Concept, Edge } from '../types';

interface GraphVisualizerProps {
  concepts: Concept[];
  edges: Edge[];
  selectedConceptId: string | null;
  onSelectConcept: (id: string) => void;
}

export const GraphVisualizer: React.FC<GraphVisualizerProps> = ({
  concepts,
  edges,
  selectedConceptId,
  onSelectConcept,
}) => {
  // Build lookup maps
  const conceptMap = useMemo(() => {
    const map = new Map<string, Concept>();
    concepts.forEach((c) => map.set(c.id, c));
    return map;
  }, [concepts]);

  // Compute topological tiers
  // Tier 0 = in-degree 0 (no prerequisites)
  // Tier k = max tier of prerequisites + 1
  const tiers = useMemo(() => {
    const prereqsOf = new Map<string, string[]>();
    concepts.forEach((c) => prereqsOf.set(c.id, []));
    edges.forEach((e) => {
      const list = prereqsOf.get(e.concept_id) ?? [];
      list.push(e.prerequisite_id);
      prereqsOf.set(e.concept_id, list);
    });

    const tierMap = new Map<string, number>();

    const getTier = (id: string, visited: Set<string>): number => {
      if (tierMap.has(id)) return tierMap.get(id)!;
      if (visited.has(id)) return 0; // cycle fallback
      visited.add(id);

      const prereqs = prereqsOf.get(id) ?? [];
      if (prereqs.length === 0) {
        tierMap.set(id, 0);
        return 0;
      }

      let maxT = 0;
      for (const p of prereqs) {
        maxT = Math.max(maxT, getTier(p, new Set(visited)) + 1);
      }
      tierMap.set(id, maxT);
      return maxT;
    };

    concepts.forEach((c) => getTier(c.id, new Set()));

    const grouped: Concept[][] = [];
    concepts.forEach((c) => {
      const t = tierMap.get(c.id) ?? 0;
      if (!grouped[t]) grouped[t] = [];
      grouped[t].push(c);
    });

    return grouped.filter(Boolean);
  }, [concepts, edges]);

  // Identify connected edges for highlight
  const connectedEdgeSet = useMemo(() => {
    if (!selectedConceptId) return new Set<string>();
    const set = new Set<string>();
    edges.forEach((e) => {
      if (e.concept_id === selectedConceptId || e.prerequisite_id === selectedConceptId) {
        set.add(`${e.prerequisite_id}->${e.concept_id}`);
      }
    });
    return set;
  }, [edges, selectedConceptId]);

  if (concepts.length === 0) {
    return (
      <div className="empty-state">
        <p>No concepts found in the graph.</p>
      </div>
    );
  }

  return (
    <div className="graph-container">
      <div className="graph-header">
        <div>
          <span className="eyebrow">DIRECTED ACYCLIC GRAPH (DAG)</span>
          <h3>Prerequisite Flow</h3>
        </div>
        <div className="graph-legend">
          <span className="legend-item">
            <span className="legend-dot root-dot" /> Foundation (No Prerequisites)
          </span>
          <span className="legend-item">
            <span className="legend-dot branch-dot" /> Composite Concept
          </span>
          <span className="legend-item">
            <span className="legend-dot target-dot" /> Applied / Terminal
          </span>
        </div>
      </div>

      <div className="graph-tiers">
        {tiers.map((tierConcepts, tierIndex) => (
          <div key={tierIndex} className="tier-column">
            <div className="tier-label">
              <span>Tier {tierIndex}</span>
              <small>
                {tierIndex === 0
                  ? 'Foundations'
                  : tierIndex === 1
                  ? 'Representations'
                  : 'Algorithms & Traversals'}
              </small>
            </div>

            <div className="tier-nodes">
              {tierConcepts.map((c) => {
                const isSelected = selectedConceptId === c.id;
                const prereqCount = edges.filter((e) => e.concept_id === c.id).length;
                const depCount = edges.filter((e) => e.prerequisite_id === c.id).length;

                return (
                  <button
                    key={c.id}
                    type="button"
                    className={`concept-node-card ${isSelected ? 'selected' : ''}`}
                    onClick={() => onSelectConcept(c.id)}
                  >
                    <div className="node-top">
                      <span className="node-slug">{c.slug}</span>
                      <span className="node-stats">
                        {prereqCount > 0 && <span title="Prerequisites">← {prereqCount}</span>}
                        {depCount > 0 && <span title="Dependents">→ {depCount}</span>}
                      </span>
                    </div>
                    <strong className="node-name">{c.name}</strong>
                    <p className="node-desc">{c.description}</p>
                  </button>
                );
              })}
            </div>
          </div>
        ))}
      </div>

      <div className="graph-edge-summary">
        <h4>Active Directed Edges ({edges.length})</h4>
        <div className="edge-chips">
          {edges.map((e) => {
            const prereq = conceptMap.get(e.prerequisite_id);
            const target = conceptMap.get(e.concept_id);
            const isHighlighted = connectedEdgeSet.has(`${e.prerequisite_id}->${e.concept_id}`);

            return (
              <span
                key={`${e.prerequisite_id}-${e.concept_id}`}
                className={`edge-chip ${isHighlighted ? 'highlighted' : ''}`}
              >
                <strong>{prereq?.name ?? e.prerequisite_id}</strong>
                <span className="arrow" aria-hidden="true">→</span>
                <span>{target?.name ?? e.concept_id}</span>
              </span>
            );
          })}
        </div>
      </div>
    </div>
  );
};
