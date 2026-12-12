package main

import (
	"net/http"
	"strconv"
	"time"
)

type ReportStatistics struct {
	TotalExperiments    int     `json:"total_experiments"`
	AverageAccuracy     float64 `json:"average_accuracy"`
	BestAccuracy        float64 `json:"best_accuracy"`
	AverageTrainingTime float64 `json:"average_training_time"`
}

type ReportResponse struct {
	Experiments []Experiment     `json:"experiments"`
	Statistics  ReportStatistics `json:"statistics"`
}

func experimentReportHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	projectID, err := optionalInt(
		r.URL.Query().Get("project_id"),
	)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid project_id")
		return
	}

	modelID, err := optionalInt(
		r.URL.Query().Get("model_id"),
	)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid model_id")
		return
	}

	datasetID, err := optionalInt(
		r.URL.Query().Get("dataset_id"),
	)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid dataset_id")
		return
	}

	minAccuracy, err := optionalFloat(
		r.URL.Query().Get("min_accuracy"),
	)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid min_accuracy")
		return
	}

	maxAccuracy, err := optionalFloat(
		r.URL.Query().Get("max_accuracy"),
	)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid max_accuracy")
		return
	}

	startDate, err := optionalDate(
		r.URL.Query().Get("start_date"),
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"start_date must be YYYY-MM-DD",
		)
		return
	}

	endDate, err := optionalDate(
		r.URL.Query().Get("end_date"),
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"end_date must be YYYY-MM-DD",
		)
		return
	}

	args := []any{
		projectID,
		modelID,
		datasetID,
		minAccuracy,
		maxAccuracy,
		startDate,
		endDate,
	}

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

		WHERE
			($1::int IS NULL OR e.project_id = $1)

			AND
			($2::int IS NULL OR e.model_id = $2)

			AND
			($3::int IS NULL OR e.dataset_id = $3)

			AND
			($4::numeric IS NULL OR e.accuracy >= $4)

			AND
			($5::numeric IS NULL OR e.accuracy <= $5)

			AND
			($6::date IS NULL OR e.experiment_date::date >= $6)

			AND
			($7::date IS NULL OR e.experiment_date::date <= $7)

		ORDER BY e.accuracy DESC
		`,
		args...,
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

	var stats ReportStatistics

	err = db.QueryRow(
		r.Context(),
		`
		SELECT
			COUNT(*),

			COALESCE(
				AVG(accuracy),
				0
			)::double precision,

			COALESCE(
				MAX(accuracy),
				0
			)::double precision,

			COALESCE(
				AVG(training_time_minutes),
				0
			)::double precision

		FROM experiments e

		WHERE
			($1::int IS NULL OR e.project_id = $1)

			AND
			($2::int IS NULL OR e.model_id = $2)

			AND
			($3::int IS NULL OR e.dataset_id = $3)

			AND
			($4::numeric IS NULL OR e.accuracy >= $4)

			AND
			($5::numeric IS NULL OR e.accuracy <= $5)

			AND
			($6::date IS NULL OR e.experiment_date::date >= $6)

			AND
			($7::date IS NULL OR e.experiment_date::date <= $7)
		`,
		args...,
	).Scan(
		&stats.TotalExperiments,
		&stats.AverageAccuracy,
		&stats.BestAccuracy,
		&stats.AverageTrainingTime,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := ReportResponse{
		Experiments: experiments,
		Statistics:  stats,
	}

	writeJSON(w, http.StatusOK, response)
}

func optionalInt(value string) (any, error) {
	if value == "" {
		return nil, nil
	}

	number, err := strconv.Atoi(value)

	if err != nil {
		return nil, err
	}

	return number, nil
}

func optionalFloat(value string) (any, error) {
	if value == "" {
		return nil, nil
	}

	number, err := strconv.ParseFloat(value, 64)

	if err != nil {
		return nil, err
	}

	return number, nil
}

func optionalDate(value string) (any, error) {
	if value == "" {
		return nil, nil
	}

	_, err := time.Parse("2006-01-02", value)

	if err != nil {
		return nil, err
	}

	return value, nil
}
