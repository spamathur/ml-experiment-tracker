-- ============================================================
-- INDEX DEMONSTRATION QUERIES
-- ============================================================


-- ------------------------------------------------------------
-- 1. Project + Date Report
--
-- Benefits from:
-- idx_experiments_project_date
-- ------------------------------------------------------------

EXPLAIN ANALYZE
SELECT
    e.experiment_id,
    e.name,
    e.accuracy,
    e.experiment_date
FROM experiments e
WHERE
    e.project_id = 1
    AND e.experiment_date::date >= '2026-10-01'
    AND e.experiment_date::date <= '2026-12-31'
ORDER BY e.experiment_date DESC;



-- ------------------------------------------------------------
-- 2. Model + Accuracy Report
--
-- Benefits from:
-- idx_experiments_model_accuracy
-- ------------------------------------------------------------

EXPLAIN ANALYZE
SELECT
    e.experiment_id,
    e.name,
    e.accuracy
FROM experiments e
WHERE
    e.model_id = 1
    AND e.accuracy >= 0.90
    AND e.accuracy <= 1.00
ORDER BY e.accuracy DESC;



-- ------------------------------------------------------------
-- 3. Dataset + Accuracy Report
--
-- Benefits from:
-- idx_experiments_dataset_accuracy
-- ------------------------------------------------------------

EXPLAIN ANALYZE
SELECT
    e.experiment_id,
    e.name,
    e.accuracy
FROM experiments e
WHERE
    e.dataset_id = 1
    AND e.accuracy >= 0.90
    AND e.accuracy <= 1.00
ORDER BY e.accuracy DESC;