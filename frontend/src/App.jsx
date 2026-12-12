import { useState } from "react";

import ManageExperiments from "./ManageExperiments";
import ReportPage from "./ReportPage";

function App() {
  const [page, setPage] = useState("manage");

  return (
    <main className="container">
      <header>
        <h1>ML Experiment Tracker</h1>

        <p>CS 348 Database Project</p>

        <nav>
          <button onClick={() => setPage("manage")}>Manage Experiments</button>

          <button onClick={() => setPage("report")}>Experiment Report</button>
        </nav>
      </header>

      {page === "manage" && <ManageExperiments />}

      {page === "report" && <ReportPage />}
    </main>
  );
}

export default App;
