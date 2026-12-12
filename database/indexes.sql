-- ============================================================
-- Stage 3 Indexes
-- These indexes support the Experiment Report filters.
-- ============================================================


-- Supports reports that filter experiments by project
-- and optionally restrict results to a date range.
CREATE INDEX IF NOT EXISTS idx_experiments_project_date
ON experiments (project_id, experiment_date);


-- Supports reports that filter experiments by model
-- and an accuracy range.
CREATE INDEX IF NOT EXISTS idx_experiments_model_accuracy
ON experiments (model_id, accuracy);


-- Supports reports that filter experiments by dataset
-- and an accuracy range.
CREATE INDEX IF NOT EXISTS idx_experiments_dataset_accuracy
ON experiments (dataset_id, accuracy);