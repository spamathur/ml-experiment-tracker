package main

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// updateExperimentWithTransaction updates the experiment and records
// the new accuracy as a metric in one atomic transaction.
//
// READ COMMITTED is used because:
//  1. The application should only work with committed data.
//  2. SELECT ... FOR UPDATE locks the selected experiment row while
//     it is being modified.
//  3. This prevents two users from modifying the same experiment row
//     at exactly the same time inside this transaction.
//
// If either the UPDATE or metric INSERT fails, the transaction is
// rolled back and neither change is committed.
func updateExperimentWithTransaction(
	ctx context.Context,
	id int,
	input ExperimentInput,
) (bool, error) {

	tx, err := db.BeginTx(
		ctx,
		pgx.TxOptions{
			IsoLevel: pgx.ReadCommitted,
		},
	)

	if err != nil {
		return false, err
	}

	// If the function exits before Commit, undo the transaction.
	defer tx.Rollback(ctx)

	// Lock this experiment row for the duration of the transaction.
	// Another transaction attempting to lock/update the same row
	// must wait until this transaction finishes.
	var experimentID int

	err = tx.QueryRow(
		ctx,
		`
		SELECT experiment_id
		FROM experiments
		WHERE experiment_id = $1
		FOR UPDATE
		`,
		id,
	).Scan(&experimentID)

	if err == pgx.ErrNoRows {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	// Update the main experiment record.
	_, err = tx.Exec(
		ctx,
		`
		UPDATE experiments

		SET
			project_id = $1,
			model_id = $2,
			dataset_id = $3,
			name = $4,
			learning_rate = $5,
			batch_size = $6,
			epochs = $7,
			accuracy = $8,
			training_time_minutes = $9,
			status = $10

		WHERE experiment_id = $11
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
		id,
	)

	if err != nil {
		return false, err
	}

	// Record the newly updated accuracy.
	//
	// This demonstrates why a transaction matters:
	// the experiment update and metric insert should either
	// BOTH succeed or BOTH fail.
	_, err = tx.Exec(
		ctx,
		`
		INSERT INTO metrics (
			experiment_id,
			metric_name,
			metric_value
		)
		VALUES ($1, $2, $3)
		`,
		id,
		"accuracy",
		input.Accuracy,
	)

	if err != nil {
		return false, err
	}

	// Both operations succeeded.
	// Make them permanently visible together.
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}

	return true, nil
}
