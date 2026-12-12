CREATE TABLE projects (
    project_id SERIAL PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);


CREATE TABLE models (
    model_id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    version VARCHAR(50),
    framework VARCHAR(100)
);


CREATE TABLE datasets (
    dataset_id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    version VARCHAR(50),
    description TEXT
);


CREATE TABLE experiments (
    experiment_id SERIAL PRIMARY KEY,

    project_id INT NOT NULL,
    model_id INT NOT NULL,
    dataset_id INT NOT NULL,

    name VARCHAR(150) NOT NULL,

    learning_rate NUMERIC(12, 10),
    batch_size INT,
    epochs INT,

    accuracy NUMERIC(5, 4),
    training_time_minutes NUMERIC(10, 2),

    status VARCHAR(30) NOT NULL DEFAULT 'completed',
    experiment_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (project_id)
        REFERENCES projects(project_id)
        ON DELETE CASCADE,

    FOREIGN KEY (model_id)
        REFERENCES models(model_id),

    FOREIGN KEY (dataset_id)
        REFERENCES datasets(dataset_id),

    CHECK (learning_rate > 0),
    CHECK (batch_size > 0),
    CHECK (epochs > 0),
    CHECK (accuracy >= 0 AND accuracy <= 1),
    CHECK (training_time_minutes >= 0),

    CHECK (
        status IN (
            'pending',
            'running',
            'completed',
            'failed'
        )
    )
);


CREATE TABLE metrics (
    metric_id SERIAL PRIMARY KEY,

    experiment_id INT NOT NULL,

    metric_name VARCHAR(50) NOT NULL,
    metric_value NUMERIC(14, 6) NOT NULL,
    step INT,
    recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (experiment_id)
        REFERENCES experiments(experiment_id)
        ON DELETE CASCADE
);

-- ============================================================
-- INDEXES
-- ============================================================

CREATE INDEX IF NOT EXISTS idx_experiments_project_date
ON experiments (project_id, experiment_date);

CREATE INDEX IF NOT EXISTS idx_experiments_model_accuracy
ON experiments (model_id, accuracy);

CREATE INDEX IF NOT EXISTS idx_experiments_dataset_accuracy
ON experiments (dataset_id, accuracy);