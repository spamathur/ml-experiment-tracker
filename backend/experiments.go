package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Experiment struct {
	ExperimentID int `json:"experiment_id"`

	ProjectID   int    `json:"project_id"`
	ProjectName string `json:"project_name"`

	ModelID   int    `json:"model_id"`
	ModelName string `json:"model_name"`

	DatasetID   int    `json:"dataset_id"`
	DatasetName string `json:"dataset_name"`

	Name string `json:"name"`

	LearningRate float64 `json:"learning_rate"`
	BatchSize    int     `json:"batch_size"`
	Epochs       int     `json:"epochs"`

	Accuracy            float64 `json:"accuracy"`
	TrainingTimeMinutes float64 `json:"training_time_minutes"`

	Status         string    `json:"status"`
	ExperimentDate time.Time `json:"experiment_date"`
}

type ExperimentInput struct {
	ProjectID int `json:"project_id"`
	ModelID   int `json:"model_id"`
	DatasetID int `json:"dataset_id"`

	Name string `json:"name"`

	LearningRate float64 `json:"learning_rate"`
	BatchSize    int     `json:"batch_size"`
	Epochs       int     `json:"epochs"`

	Accuracy            float64 `json:"accuracy"`
	TrainingTimeMinutes float64 `json:"training_time_minutes"`

	Status string `json:"status"`
}

func experimentsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		getExperiments(w, r)

	case http.MethodPost:
		createExperiment(w, r)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func experimentByIDHandler(w http.ResponseWriter, r *http.Request) {
	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/experiments/",
	)

	id, err := strconv.Atoi(idText)

	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid experiment id")
		return
	}

	switch r.Method {

	case http.MethodPut:
		updateExperiment(w, r, id)

	case http.MethodDelete:
		deleteExperiment(w, r, id)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func getExperiments(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(
		r.Context(),
		`
		SELECT
			e.experiment_id,

			e.project_id,
			p.name,

			e.model_id,
			m.name,

			e.dataset_id,
			d.name,

			e.name,

			COALESCE(e.learning_rate, 0)::double precision,
			COALESCE(e.batch_size, 0),
			COALESCE(e.epochs, 0),

			COALESCE(e.accuracy, 0)::double precision,
			COALESCE(e.training_time_minutes, 0)::double precision,

			e.status,
			e.experiment_date

		FROM experiments e

		JOIN projects p
			ON e.project_id = p.project_id

		JOIN models m
			ON e.model_id = m.model_id

		JOIN datasets d
			ON e.dataset_id = d.dataset_id

		ORDER BY e.experiment_date DESC
		`,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	defer rows.Close()

	experiments := []Experiment{}

	for rows.Next() {
		var experiment Experiment

		err := rows.Scan(
			&experiment.ExperimentID,

			&experiment.ProjectID,
			&experiment.ProjectName,

			&experiment.ModelID,
			&experiment.ModelName,

			&experiment.DatasetID,
			&experiment.DatasetName,

			&experiment.Name,

			&experiment.LearningRate,
			&experiment.BatchSize,
			&experiment.Epochs,

			&experiment.Accuracy,
			&experiment.TrainingTimeMinutes,

			&experiment.Status,
			&experiment.ExperimentDate,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		experiments = append(experiments, experiment)
	}

	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, experiments)
}

func createExperiment(w http.ResponseWriter, r *http.Request) {
	var input ExperimentInput

	err := json.NewDecoder(r.Body).Decode(&input)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if input.Name == "" {
		writeError(w, http.StatusBadRequest, "experiment name is required")
		return
	}

	if input.ProjectID <= 0 ||
		input.ModelID <= 0 ||
		input.DatasetID <= 0 {

		writeError(
			w,
			http.StatusBadRequest,
			"project, model, and dataset are required",
		)
		return
	}

	if input.Status == "" {
		input.Status = "completed"
	}

	var experimentID int

	err = db.QueryRow(
		r.Context(),
		`
		INSERT INTO experiments (
			project_id,
			model_id,
			dataset_id,
			name,
			learning_rate,
			batch_size,
			epochs,
			accuracy,
			training_time_minutes,
			status
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10
		)
		RETURNING experiment_id
		`,
		input.ProjectID,
		input.ModelID,
		input.DatasetID,
		input.Name,
		input.LearningRate,
		input.BatchSize,
		input.Epochs,
		input.Accuracy,
		input.TrainingTimeMinutes,
		input.Status,
	).Scan(&experimentID)

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(
		w,
		http.StatusCreated,
		map[string]any{
			"message":       "experiment created",
			"experiment_id": experimentID,
		},
	)
}

func updateExperiment(
	w http.ResponseWriter,
	r *http.Request,
	id int,
) {
	var input ExperimentInput

	err := json.NewDecoder(r.Body).Decode(&input)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid JSON",
		)
		return
	}

	if input.Name == "" {
		writeError(
			w,
			http.StatusBadRequest,
			"experiment name is required",
		)
		return
	}

	if input.ProjectID <= 0 ||
		input.ModelID <= 0 ||
		input.DatasetID <= 0 {

		writeError(
			w,
			http.StatusBadRequest,
			"project, model, and dataset are required",
		)
		return
	}

	if input.Status == "" {
		input.Status = "completed"
	}

	updated, err := updateExperimentWithTransaction(
		r.Context(),
		id,
		input,
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	if !updated {
		writeError(
			w,
			http.StatusNotFound,
			"experiment not found",
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		map[string]string{
			"message": "experiment updated",
		},
	)
}

func deleteExperiment(
	w http.ResponseWriter,
	r *http.Request,
	id int,
) {
	result, err := db.Exec(
		r.Context(),
		`
		DELETE FROM experiments
		WHERE experiment_id = $1
		`,
		id,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if result.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "experiment not found")
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		map[string]string{
			"message": "experiment deleted",
		},
	)
}
