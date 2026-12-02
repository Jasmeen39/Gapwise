package concept

// HasPath checks if a directed path exists from start to target following prerequisite edges.
// In the prerequisite graph:
// An edge exists from Prerequisite -> Dependent (i.e. PrerequisiteID -> ConceptID).
//
// If we want to add an edge: Prereq -> Concept, we must check if a path already exists from
// Concept -> Prereq. If Concept can reach Prereq, adding Prereq -> Concept would complete a cycle.
func HasPath(edges []Edge, from, to string) bool {
	if from == to {
		return true
	}

	// Build adjacency list: node -> list of concepts that depend on it
	adj := make(map[string][]string)
	for _, e := range edges {
		adj[e.PrerequisiteID] = append(adj[e.PrerequisiteID], e.ConceptID)
	}

	// Breadth-First Search (BFS) to find if 'to' is reachable from 'from'
	queue := []string{from}
	visited := make(map[string]bool)
	visited[from] = true

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if curr == to {
			return true
		}

		for _, neighbor := range adj[curr] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	return false
}

// WouldCreateCycle determines whether adding the directed relationship
// (prereqID -> conceptID) would introduce a cycle into the graph.
func WouldCreateCycle(existingEdges []Edge, conceptID, prereqID string) bool {
	if conceptID == prereqID {
		return true
	}
	// A cycle occurs if conceptID can already reach prereqID through existing dependency paths
	return HasPath(existingEdges, conceptID, prereqID)
}
