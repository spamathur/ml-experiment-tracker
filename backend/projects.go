package main

import "net/http"

type Project struct {
	ProjectID int    `json:"project_id"`
	Name      string `json:"name"`
}

func projectsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	rows, err := db.Query(
		r.Context(),
		`
		SELECT project_id, name
		FROM projects
		ORDER BY name
		`,
	)

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	defer rows.Close()

	projects := []Project{}

	for rows.Next() {
		var project Project

		err := rows.Scan(
			&project.ProjectID,
			&project.Name,
		)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		projects = append(projects, project)
	}

	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, projects)
}
