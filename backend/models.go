package main

import "net/http"

type Model struct {
	ModelID int    `json:"model_id"`
	Name    string `json:"name"`
}

func modelsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	rows, err := db.Query(
		r.Context(),
		`
		SELECT model_id, name
		FROM models
		ORDER BY name
		`,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	defer rows.Close()

	models := []Model{}

	for rows.Next() {
		var model Model

		err := rows.Scan(
			&model.ModelID,
			&model.Name,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		models = append(models, model)
	}

	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, models)
}
