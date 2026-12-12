import { useEffect, useState } from "react";

import {
  getDatasets,
  getExperimentReport,
  getModels,
  getProjects,
} from "./api";

const emptyFilters = {
  project_id: "",
  model_id: "",
  dataset_id: "",
  min_accuracy: "",
  max_accuracy: "",
  start_date: "",
  end_date: "",
};

function ReportPage() {
  const [projects, setProjects] = useState([]);
  const [models, setModels] = useState([]);
  const [datasets, setDatasets] = useState([]);

  const [filters, setFilters] = useState(emptyFilters);

  const [report, setReport] = useState(null);

  const [message, setMessage] = useState("");

  useEffect(() => {
    async function loadOptions() {
      try {
        const [projectData, modelData, datasetData] = await Promise.all([
          getProjects(),
          getModels(),
          getDatasets(),
        ]);

        setProjects(projectData);
        setModels(modelData);
        setDatasets(datasetData);
      } catch (error) {
        setMessage(error.message);
      }
    }

    loadOptions();
  }, []);

  function handleChange(event) {
    const { name, value } = event.target;

    setFilters((previous) => ({
      ...previous,
      [name]: value,
    }));
  }

  async function generateReport(event) {
    event.preventDefault();

    try {
      const data = await getExperimentReport(filters);

      setReport(data);
      setMessage("");
    } catch (error) {
      setMessage(error.message);
    }
  }

  return (
    <div>
      <h2>Experiment Report</h2>

      {message && <p className="message">{message}</p>}

      <form className="report-form" onSubmit={generateReport}>
        <label>
          Project
          <select
            name="project_id"
            value={filters.project_id}
            onChange={handleChange}
          >
            <option value="">All Projects</option>

            {projects.map((project) => (
              <option key={project.project_id} value={project.project_id}>
                {project.name}
              </option>
            ))}
          </select>
        </label>

        <label>
          Model
          <select
            name="model_id"
            value={filters.model_id}
            onChange={handleChange}
          >
            <option value="">All Models</option>

            {models.map((model) => (
              <option key={model.model_id} value={model.model_id}>
                {model.name}
              </option>
            ))}
          </select>
        </label>

        <label>
          Dataset
          <select
            name="dataset_id"
            value={filters.dataset_id}
            onChange={handleChange}
          >
            <option value="">All Datasets</option>

            {datasets.map((dataset) => (
              <option key={dataset.dataset_id} value={dataset.dataset_id}>
                {dataset.name}
              </option>
            ))}
          </select>
        </label>

        <label>
          Minimum Accuracy
          <input
            name="min_accuracy"
            type="number"
            step="any"
            min="0"
            max="1"
            value={filters.min_accuracy}
            onChange={handleChange}
          />
        </label>

        <label>
          Maximum Accuracy
          <input
            name="max_accuracy"
            type="number"
            step="any"
            min="0"
            max="1"
            value={filters.max_accuracy}
            onChange={handleChange}
          />
        </label>

        <label>
          Start Date
          <input
            name="start_date"
            type="date"
            value={filters.start_date}
            onChange={handleChange}
          />
        </label>

        <label>
          End Date
          <input
            name="end_date"
            type="date"
            value={filters.end_date}
            onChange={handleChange}
          />
        </label>

        <button type="submit">Generate Report</button>
      </form>

      {report && (
        <>
          <section className="statistics">
            <h2>Statistics</h2>

            <p>Total Experiments: {report.statistics.total_experiments}</p>

            <p>
              Average Accuracy:{" "}
              {(report.statistics.average_accuracy * 100).toFixed(2)}%
            </p>

            <p>
              Best Accuracy:{" "}
              {(report.statistics.best_accuracy * 100).toFixed(2)}%
            </p>

            <p>
              Average Training Time:{" "}
              {report.statistics.average_training_time.toFixed(2)} minutes
            </p>
          </section>

          <div className="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>Experiment</th>
                  <th>Project</th>
                  <th>Model</th>
                  <th>Dataset</th>
                  <th>Accuracy</th>
                  <th>Training Time</th>
                  <th>Date</th>
                </tr>
              </thead>

              <tbody>
                {report.experiments.map((experiment) => (
                  <tr key={experiment.experiment_id}>
                    <td>{experiment.name}</td>

                    <td>{experiment.project_name}</td>

                    <td>{experiment.model_name}</td>

                    <td>{experiment.dataset_name}</td>

                    <td>{(experiment.accuracy * 100).toFixed(2)}%</td>

                    <td>{experiment.training_time_minutes} min</td>

                    <td>
                      {new Date(
                        experiment.experiment_date,
                      ).toLocaleDateString()}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </div>
  );
}

export default ReportPage;
