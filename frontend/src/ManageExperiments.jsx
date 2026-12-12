import { useEffect, useState } from "react";

import {
  createExperiment,
  deleteExperiment,
  getDatasets,
  getExperiments,
  getModels,
  getProjects,
  updateExperiment,
} from "./api";

const emptyForm = {
  name: "",
  project_id: "",
  model_id: "",
  dataset_id: "",
  learning_rate: "",
  batch_size: "",
  epochs: "",
  accuracy: "",
  training_time_minutes: "",
  status: "completed",
};

function ManageExperiments() {
  const [projects, setProjects] = useState([]);
  const [models, setModels] = useState([]);
  const [datasets, setDatasets] = useState([]);
  const [experiments, setExperiments] = useState([]);

  const [form, setForm] = useState(emptyForm);

  const [editingID, setEditingID] = useState(null);

  const [message, setMessage] = useState("");

  async function loadData() {
    try {
      const [projectData, modelData, datasetData, experimentData] =
        await Promise.all([
          getProjects(),
          getModels(),
          getDatasets(),
          getExperiments(),
        ]);

      setProjects(projectData);
      setModels(modelData);
      setDatasets(datasetData);
      setExperiments(experimentData);
    } catch (error) {
      setMessage(error.message);
    }
  }

  useEffect(() => {
    loadData();
  }, []);

  function handleChange(event) {
    const { name, value } = event.target;

    setForm((previous) => ({
      ...previous,
      [name]: value,
    }));
  }

  function buildPayload() {
    return {
      name: form.name,

      project_id: Number(form.project_id),
      model_id: Number(form.model_id),
      dataset_id: Number(form.dataset_id),

      learning_rate: Number(form.learning_rate),
      batch_size: Number(form.batch_size),
      epochs: Number(form.epochs),

      accuracy: Number(form.accuracy),

      training_time_minutes: Number(form.training_time_minutes),

      status: form.status,
    };
  }

  async function handleSubmit(event) {
    event.preventDefault();

    try {
      const payload = buildPayload();

      if (editingID !== null) {
        await updateExperiment(editingID, payload);

        setMessage("Experiment updated successfully.");
      } else {
        await createExperiment(payload);

        setMessage("Experiment created successfully.");
      }

      setForm(emptyForm);
      setEditingID(null);

      await loadData();
    } catch (error) {
      setMessage(error.message);
    }
  }

  function handleEdit(experiment) {
    setEditingID(experiment.experiment_id);

    setForm({
      name: experiment.name,

      project_id: String(experiment.project_id),
      model_id: String(experiment.model_id),
      dataset_id: String(experiment.dataset_id),

      learning_rate: String(experiment.learning_rate),
      batch_size: String(experiment.batch_size),
      epochs: String(experiment.epochs),

      accuracy: String(experiment.accuracy),

      training_time_minutes: String(experiment.training_time_minutes),

      status: experiment.status,
    });

    window.scrollTo({
      top: 0,
      behavior: "smooth",
    });
  }

  async function handleDelete(id) {
    const confirmed = window.confirm("Delete this experiment?");

    if (!confirmed) {
      return;
    }

    try {
      await deleteExperiment(id);

      setMessage("Experiment deleted successfully.");

      await loadData();
    } catch (error) {
      setMessage(error.message);
    }
  }

  function cancelEdit() {
    setEditingID(null);
    setForm(emptyForm);
  }

  return (
    <div>
      <h2>Manage Experiments</h2>

      {message && <p className="message">{message}</p>}

      <form className="experiment-form" onSubmit={handleSubmit}>
        <label>
          Experiment Name
          <input
            name="name"
            value={form.name}
            onChange={handleChange}
            required
          />
        </label>

        <label>
          Project
          <select
            name="project_id"
            value={form.project_id}
            onChange={handleChange}
            required
          >
            <option value="">Select Project</option>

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
            value={form.model_id}
            onChange={handleChange}
            required
          >
            <option value="">Select Model</option>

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
            value={form.dataset_id}
            onChange={handleChange}
            required
          >
            <option value="">Select Dataset</option>

            {datasets.map((dataset) => (
              <option key={dataset.dataset_id} value={dataset.dataset_id}>
                {dataset.name}
              </option>
            ))}
          </select>
        </label>

        <label>
          Learning Rate
          <input
            name="learning_rate"
            type="number"
            step="any"
            value={form.learning_rate}
            onChange={handleChange}
            required
          />
        </label>

        <label>
          Batch Size
          <input
            name="batch_size"
            type="number"
            value={form.batch_size}
            onChange={handleChange}
            required
          />
        </label>

        <label>
          Epochs
          <input
            name="epochs"
            type="number"
            value={form.epochs}
            onChange={handleChange}
            required
          />
        </label>

        <label>
          Accuracy
          <input
            name="accuracy"
            type="number"
            step="any"
            min="0"
            max="1"
            value={form.accuracy}
            onChange={handleChange}
            required
          />
        </label>

        <label>
          Training Time (minutes)
          <input
            name="training_time_minutes"
            type="number"
            step="any"
            min="0"
            value={form.training_time_minutes}
            onChange={handleChange}
            required
          />
        </label>

        <label>
          Status
          <select name="status" value={form.status} onChange={handleChange}>
            <option value="pending">Pending</option>

            <option value="running">Running</option>

            <option value="completed">Completed</option>

            <option value="failed">Failed</option>
          </select>
        </label>

        <div className="button-row">
          <button type="submit">
            {editingID !== null ? "Update Experiment" : "Add Experiment"}
          </button>

          {editingID !== null && (
            <button type="button" onClick={cancelEdit}>
              Cancel
            </button>
          )}
        </div>
      </form>

      <h2>Existing Experiments</h2>

      <div className="table-wrapper">
        <table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Project</th>
              <th>Model</th>
              <th>Dataset</th>
              <th>Accuracy</th>
              <th>Status</th>
              <th>Actions</th>
            </tr>
          </thead>

          <tbody>
            {experiments.map((experiment) => (
              <tr key={experiment.experiment_id}>
                <td>{experiment.name}</td>

                <td>{experiment.project_name}</td>

                <td>{experiment.model_name}</td>

                <td>{experiment.dataset_name}</td>

                <td>{(experiment.accuracy * 100).toFixed(2)}%</td>

                <td>{experiment.status}</td>

                <td>
                  <button onClick={() => handleEdit(experiment)}>Edit</button>

                  <button
                    onClick={() => handleDelete(experiment.experiment_id)}
                  >
                    Delete
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export default ManageExperiments;
