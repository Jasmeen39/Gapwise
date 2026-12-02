import { useCallback, useEffect, useState } from 'react';
import { api } from './api';
import type { Concept, ConceptWithRelations, CreateConceptInput, Edge } from './types';
import { ConceptList } from './components/ConceptList';
import { ConceptDetail } from './components/ConceptDetail';
import { GraphVisualizer } from './components/GraphVisualizer';
import { CreateConceptModal } from './components/CreateConceptModal';

type ApiStatus = 'checking' | 'connected' | 'error';
type ActiveTab = 'catalog' | 'graph';

export default function App() {
  const [apiStatus, setApiStatus] = useState<ApiStatus>('checking');
  const [apiError, setApiError] = useState<string | null>(null);

  const [activeTab, setActiveTab] = useState<ActiveTab>('catalog');
  const [concepts, setConcepts] = useState<Concept[]>([]);
  const [edges, setEdges] = useState<Edge[]>([]);

  const [selectedConceptId, setSelectedConceptId] = useState<string | null>(null);
  const [selectedConceptDetail, setSelectedConceptDetail] = useState<ConceptWithRelations | null>(null);

  const [isLoading, setIsLoading] = useState(true);
  const [isModalOpen, setIsModalOpen] = useState(false);

  // 1. Check Backend Health
  const checkHealth = useCallback(async () => {
    setApiStatus('checking');
    try {
      await api.checkHealth();
      setApiStatus('connected');
      setApiError(null);
    } catch (err) {
      setApiStatus('error');
      setApiError(err instanceof Error ? err.message : 'Cannot connect to API server');
    }
  }, []);

  // 2. Load Concepts and Graph
  const loadData = useCallback(async () => {
    setIsLoading(true);
    try {
      const [conceptList, graphData] = await Promise.all([
        api.listConcepts(),
        api.getGraph(),
      ]);
      setConcepts(conceptList);
      setEdges(graphData.edges);

      // Select first concept if none selected
      if (conceptList.length > 0 && !selectedConceptId) {
        setSelectedConceptId(conceptList[0].id);
      }
    } catch (err) {
      setApiError(err instanceof Error ? err.message : 'Failed to load concept data');
    } finally {
      setIsLoading(false);
    }
  }, [selectedConceptId]);

  // 3. Load Selected Concept Details
  const loadConceptDetail = useCallback(async (id: string) => {
    try {
      const detail = await api.getConcept(id);
      setSelectedConceptDetail(detail);
    } catch (err) {
      console.error('Failed to load concept details:', err);
    }
  }, []);

  useEffect(() => {
    void checkHealth();
    void loadData();
  }, [checkHealth, loadData]);

  useEffect(() => {
    if (selectedConceptId) {
      void loadConceptDetail(selectedConceptId);
    } else {
      setSelectedConceptDetail(null);
    }
  }, [selectedConceptId, loadConceptDetail]);

  // Action Handlers
  const handleCreateConcept = async (input: CreateConceptInput) => {
    const created = await api.createConcept(input);
    await loadData();
    setSelectedConceptId(created.id);
  };

  const handleDeleteConcept = async (id: string) => {
    await api.deleteConcept(id);
    setSelectedConceptId(null);
    setSelectedConceptDetail(null);
    await loadData();
  };

  const handleAddPrerequisite = async (conceptId: string, prerequisiteId: string) => {
    await api.addPrerequisite(conceptId, prerequisiteId);
    await Promise.all([loadConceptDetail(conceptId), loadData()]);
  };

  const handleRemovePrerequisite = async (conceptId: string, prerequisiteId: string) => {
    await api.removePrerequisite(conceptId, prerequisiteId);
    await Promise.all([loadConceptDetail(conceptId), loadData()]);
  };

  return (
    <main className="page-shell">
      {/* Top Header */}
      <header className="topbar">
        <div className="brand-mark" aria-hidden="true">GW</div>
        <div className="topbar-info">
          <p className="eyebrow">SPRINT 1 · KNOWLEDGE DOMAIN & GRAPH</p>
          <h1>Gapwise Concept Explorer</h1>
        </div>
        <div className="topbar-health">
          <span className={`status-dot ${apiStatus}`} title={`Backend Status: ${apiStatus}`} />
          <span className="health-label">
            {apiStatus === 'connected' ? 'API Online' : apiStatus === 'checking' ? 'Connecting...' : 'Offline'}
          </span>
          <button type="button" className="btn-refresh" onClick={() => { void checkHealth(); void loadData(); }} title="Refresh">
            ↻
          </button>
        </div>
      </header>

      {/* Hero / Navigation Tabs */}
      <section className="controls-bar">
        <div className="nav-tabs" role="tablist">
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'catalog'}
            className={`tab-btn ${activeTab === 'catalog' ? 'active' : ''}`}
            onClick={() => setActiveTab('catalog')}
          >
            Concepts & Details ({concepts.length})
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={activeTab === 'graph'}
            className={`tab-btn ${activeTab === 'graph' ? 'active' : ''}`}
            onClick={() => setActiveTab('graph')}
          >
            Prerequisite Graph ({edges.length} edges)
          </button>
        </div>

        <button type="button" className="btn-primary" onClick={() => setIsModalOpen(true)}>
          + Create Concept
        </button>
      </section>

      {/* Error Banner */}
      {apiError && (
        <div className="result-block failure" role="alert">
          <strong>Backend Connection Notice:</strong>
          <span>{apiError}</span>
          <span className="hint">Make sure the Go API is running at http://localhost:8080 and PostgreSQL on port 5433.</span>
        </div>
      )}

      {/* Main Workspace Content */}
      {isLoading ? (
        <div className="loading-state">
          <div className="spinner" />
          <p>Loading concept catalog and graph data...</p>
        </div>
      ) : activeTab === 'catalog' ? (
        <section className="catalog-layout">
          <ConceptList
            concepts={concepts}
            selectedConceptId={selectedConceptId}
            onSelectConcept={setSelectedConceptId}
            onOpenCreateModal={() => setIsModalOpen(true)}
          />

          <div className="detail-container">
            {selectedConceptDetail ? (
              <ConceptDetail
                concept={selectedConceptDetail}
                allConcepts={concepts}
                onSelectConcept={setSelectedConceptId}
                onAddPrerequisite={handleAddPrerequisite}
                onRemovePrerequisite={handleRemovePrerequisite}
                onDeleteConcept={handleDeleteConcept}
              />
            ) : (
              <div className="detail-empty">
                <h3>Select a concept</h3>
                <p>Choose a concept from the list on the left to inspect its prerequisites and dependents.</p>
              </div>
            )}
          </div>
        </section>
      ) : (
        <section className="graph-layout">
          <GraphVisualizer
            concepts={concepts}
            edges={edges}
            selectedConceptId={selectedConceptId}
            onSelectConcept={(id) => {
              setSelectedConceptId(id);
              setActiveTab('catalog');
            }}
          />
        </section>
      )}

      {/* Create Concept Modal */}
      <CreateConceptModal
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
        onCreate={handleCreateConcept}
      />

      {/* Footer */}
      <footer className="page-footer">
        <span>Gapwise — Concept Management & Prerequisite Graph</span>
        <span>Directed Acyclic Graph (DAG) with Cycle Prevention</span>
      </footer>
    </main>
  );
}
