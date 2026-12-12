package main

import "net/http"

type Dataset struct {
	DatasetID int    `json:"dataset_id"`
	Name      string `json:"name"`
}

func datasetsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	rows, err := db.Query(
		r.Context(),
		`
		SELECT dataset_id, name
		FROM datasets
		ORDER BY name
		`,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	defer rows.Close()

	datasets := []Dataset{}

	for rows.Next() {
		var dataset Dataset

		err := rows.Scan(
			&dataset.DatasetID,
			&dataset.Name,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		datasets = append(datasets, dataset)
	}

	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, datasets)
}
