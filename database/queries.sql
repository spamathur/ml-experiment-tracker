-- ========================================
-- GET PROJECTS
-- ========================================

SELECT project_id, name
FROM projects
ORDER BY name;


-- ========================================
-- GET MODELS
-- ========================================

SELECT model_id, name
FROM models
ORDER BY name;


-- ========================================
-- GET DATASETS
-- ========================================

SELECT dataset_id, name
FROM datasets
ORDER BY name;

-- ========================================
-- GET EXPERIMENTS
-- ========================================

SELECT
    e.experiment_id,
    e.name,
    p.name AS project_name,
    m.name AS model_name,
    d.name AS dataset_name,
    e.learning_rate,
    e.batch_size,
    e.epochs,
    e.accuracy,
    e.training_time_minutes,
    e.status,
    e.experiment_date
FROM experiments e
JOIN projects p
    ON e.project_id = p.project_id
JOIN models m
    ON e.model_id = m.model_id
JOIN datasets d
    ON e.dataset_id = d.dataset_id
ORDER BY e.experiment_date DESC;

-- ========================================
-- EXPERIMENT REPORT
-- ========================================

SELECT
    e.experiment_id,
    e.name,
    p.name AS project_name,
    m.name AS model_name,
    d.name AS dataset_name,
    e.accuracy,
    e.training_time_minutes,
    e.experiment_date
FROM experiments e
JOIN projects p
    ON e.project_id = p.project_id
JOIN models m
    ON e.model_id = m.model_id
JOIN datasets d
    ON e.dataset_id = d.dataset_id
WHERE e.accuracy BETWEEN 0.90 AND 1.00
ORDER BY e.accuracy DESC;

-- ========================================
-- REPORT STATS
-- ========================================

SELECT
    COUNT(*) AS total_experiments,
    AVG(accuracy) AS average_accuracy,
    MAX(accuracy) AS best_accuracy,
    AVG(training_time_minutes) AS average_training_time
FROM experiments
WHERE accuracy BETWEEN 0.90 AND 1.00;