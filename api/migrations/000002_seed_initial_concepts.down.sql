-- 000002_seed_initial_concepts.down.sql
-- Remove the seeded prerequisite relationships and concepts by their known slugs.

-- 1. Remove prerequisite relationships where the concept is one of the seeded slugs
DELETE FROM concept_prerequisites
WHERE concept_id IN (
    SELECT id FROM concepts WHERE slug IN (
        'tree-traversal',
        'graph-representation',
        'dfs',
        'bfs'
    )
);

-- 2. Remove the seeded concepts by their unique slugs
DELETE FROM concepts
WHERE slug IN (
    'arrays',
    'recursion',
    'queues',
    'binary-trees',
    'tree-traversal',
    'graphs',
    'graph-representation',
    'dfs',
    'bfs'
);

