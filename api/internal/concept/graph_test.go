package concept

import (
	"testing"
)

func TestWouldCreateCycle(t *testing.T) {
	// Sample graph:
	// Arrays (A) -> Graph Representation (GR)
	// Graphs (G) -> Graph Representation (GR)
	// Graph Representation (GR) -> DFS (D)
	// Graph Representation (GR) -> BFS (B)
	// Queues (Q) -> BFS (B)
	edges := []Edge{
		{ConceptID: "GR", PrerequisiteID: "A"},
		{ConceptID: "GR", PrerequisiteID: "G"},
		{ConceptID: "D", PrerequisiteID: "GR"},
		{ConceptID: "B", PrerequisiteID: "GR"},
		{ConceptID: "B", PrerequisiteID: "Q"},
	}

	tests := []struct {
		name        string
		conceptID   string
		prereqID    string
		expectCycle bool
	}{
		{
			name:        "Self loop",
			conceptID:   "A",
			prereqID:    "A",
			expectCycle: true,
		},
		{
			name:        "Valid new prerequisite: A -> B (no cycle)",
			conceptID:   "B",
			prereqID:    "A",
			expectCycle: false, // A is already a prereq of GR which is prereq of B; adding direct edge is redundant but DAG valid
		},
		{
			name:        "Valid independent edge: Recursion -> BinaryTrees",
			conceptID:   "BT",
			prereqID:    "R",
			expectCycle: false,
		},
		{
			name:        "Direct cycle: GR -> A (when A -> GR already exists)",
			conceptID:   "A",
			prereqID:    "GR",
			expectCycle: true,
		},
		{
			name:        "Transitive cycle: DFS -> A (when A -> GR -> DFS already exists)",
			conceptID:   "A",
			prereqID:    "D",
			expectCycle: true,
		},
		{
			name:        "Transitive cycle: BFS -> G (when G -> GR -> BFS already exists)",
			conceptID:   "G",
			prereqID:    "B",
			expectCycle: true,
		},
		{
			name:        "Non-cycle branch: DFS -> BFS (siblings with shared parent GR, no path between them)",
			conceptID:   "B",
			prereqID:    "D",
			expectCycle: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := WouldCreateCycle(edges, tc.conceptID, tc.prereqID)
			if got != tc.expectCycle {
				t.Fatalf("WouldCreateCycle(concept=%q, prereq=%q) = %v; want %v",
					tc.conceptID, tc.prereqID, got, tc.expectCycle)
			}
		})
	}
}
