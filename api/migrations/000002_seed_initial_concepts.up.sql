-- 000002_seed_initial_concepts.up.sql
-- Seed the initial 9 foundational DSA concepts and their prerequisite relationships.

-- 1. Insert initial concepts (idempotent via ON CONFLICT on unique slug)
INSERT INTO concepts (name, slug, description)
VALUES
    ('Arrays', 'arrays', 'Contiguous memory data structure that stores elements of the same type with index-based access.'),
    ('Recursion', 'recursion', 'Problem-solving method where a function calls itself to solve smaller instances of the same problem.'),
    ('Queues', 'queues', 'Linear First-In, First-Out (FIFO) data structure supporting enqueue and dequeue operations.'),
    ('Binary Trees', 'binary-trees', 'Hierarchical tree data structure in which each node has at most two children (left and right).'),
    ('Tree Traversal', 'tree-traversal', 'Techniques for systematically visiting every node in a tree, such as preorder, inorder, and postorder.'),
    ('Graphs', 'graphs', 'Non-linear data structure consisting of a set of vertices (nodes) connected by edges.'),
    ('Graph Representation', 'graph-representation', 'Methods for storing graphs in memory, primarily adjacency lists and adjacency matrices.'),
    ('DFS', 'dfs', 'Depth-First Search algorithm that explores as deep as possible along each branch before backtracking.'),
    ('BFS', 'bfs', 'Breadth-First Search algorithm that explores neighbor nodes level by level across a graph or tree.')
ON CONFLICT (slug) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    updated_at = CURRENT_TIMESTAMP;

-- 2. Insert prerequisite relationships by dynamically resolving concept UUIDs from slugs
INSERT INTO concept_prerequisites (concept_id, prerequisite_id)
SELECT c.id, p.id
FROM (
    VALUES
        ('tree-traversal', 'binary-trees'),
        ('tree-traversal', 'recursion'),
        ('graph-representation', 'arrays'),
        ('graph-representation', 'graphs'),
        ('dfs', 'graph-representation'),
        ('bfs', 'graph-representation'),
        ('bfs', 'queues')
) AS edges(concept_slug, prerequisite_slug)
JOIN concepts c ON c.slug = edges.concept_slug
JOIN concepts p ON p.slug = edges.prerequisite_slug
ON CONFLICT (concept_id, prerequisite_id) DO NOTHING;

