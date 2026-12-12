const API_URL = "http://localhost:8080/api";

async function request(url, options = {}) {
  const response = await fetch(`${API_URL}${url}`, options);

  const data = await response.json();

  if (!response.ok) {
    throw new Error(data.error || "Request failed");
  }

  return data;
}

export function getProjects() {
  return request("/projects");
}

export function getModels() {
  return request("/models");
}

export function getDatasets() {
  return request("/datasets");
}

export function getExperiments() {
  return request("/experiments");
}

export function createExperiment(experiment) {
  return request("/experiments", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(experiment),
  });
}

export function updateExperiment(id, experiment) {
  return request(`/experiments/${id}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(experiment),
  });
}

export function deleteExperiment(id) {
  return request(`/experiments/${id}`, {
    method: "DELETE",
  });
}

export function getExperimentReport(filters) {
  const params = new URLSearchParams();

  Object.entries(filters).forEach(([key, value]) => {
    if (value !== "") {
      params.append(key, value);
    }
  });

  const query = params.toString();

  return request(`/reports/experiments${query ? `?${query}` : ""}`);
}
