ML Experiment Tracker

A database-backed web application for tracking machine learning experiments, runs, models, datasets, hyperparameters, and metrics.

Tech Stack = (React + Vite + JavaScript) + (Go REST API) + (PostgreSQL)

              React
                │
                │ fetch()
                ▼
              Go API
                │
                │ pgxpool
                ▼
            PostgreSQL
                │
       ┌────────┼────────┐
       ▼        ▼        ▼
    projects   models   datasets
       \        |        /
        \       |       /
         ▼      ▼      ▼
           experiments
                │
                ▼
              metrics

Main Idea:
PostgreSQL row -> Go struct -> JSON -> React

Project Goal
The goal is to build a lightweight ML experiment tracking system similar in spirit to tools such as Weights & Biases.

A user should eventually be able to:

Create and manage ML experiments
Record individual training runs
Associate runs with models and datasets
Store hyperparameters such as learning rate and batch size
Record metrics such as accuracy, loss, precision, recall, and training time
Filter experiment runs
Generate reports and aggregate statistics from the database
The project is intentionally database-focused. The frontend only needs to be usable enough to expose the required database functionality.

Planned Data Model
The exact schema may change, but the application will likely contain entities such as:

Projects
Experiments
Runs
Models
Datasets
Hyperparameters
Metrics
Hardware
Example relationships:

A project can contain many experiments.
An experiment can contain many runs.
A run can use one model and one dataset.
A run can have many hyperparameters.
A run can produce many metrics.
CS 348 Core Features
The application should eventually implement two main features.

1. CRUD Interface
   A user will be able to create, edit, and delete data for a main entity.

For this project, the primary entity will most likely be an experiment or experiment run.

For example, a user could:

Create a run
Select its experiment
Select a model and dataset
Enter hyperparameters
Edit run information
Delete a run 2. Report Interface
The application will include a report page where the user can filter runs and calculate useful statistics.

Possible filters include:

Experiment
Model
Dataset
Date
Accuracy threshold
Training status
Possible statistics include:

Best accuracy
Average training time
Number of runs per experiment
Average metric value
Best-performing model
Best-performing hyperparameter configuration
These reports will be good opportunities to use SQL joins, grouping, aggregation, filtering, and indexing.

Current Progress
Stage 1 is assumed to be complete.

Completed
Selected the project idea: ML Experiment Tracker
Selected the technology stack:
React frontend
Go backend
PostgreSQL database
Installed Go
Installed Node.js and npm
Installed PostgreSQL
Created the React application with Vite
Created a basic Go backend
Created a test REST endpoint at /api/hello
Connected the React frontend to the Go backend
Created a basic project page displaying:
Project name
Technology stack
Backend connection status
Verified that PostgreSQL is installed
Recorded the Stage 1 demonstration
Project Structure
ml-experiment-tracker/
├── backend/
│ ├── go.mod
│ ├── go.sum
│ └── main.go
│
├── frontend/
│ ├── package.json
│ ├── package-lock.json
│ ├── index.html
│ └── src/
│ ├── App.jsx
│ └── main.jsx
│
└── README.md
Running the Project
Start the Go backend
cd backend
go run main.go
The backend should run at:

http://localhost:8080
The current test endpoint is:

http://localhost:8080/api/hello
Start the React frontend
Open another terminal:

cd frontend
npm install
npm run dev
The frontend will usually run at:

http://localhost:5173
Go Crash Course for This Project
You do not need to become a Go expert to complete this project. The most important concepts are below.

1. Packages
   Every Go file belongs to a package.

package main
package main means the code builds into an executable program.

2. Imports
   Libraries are imported at the top of a file.

import (
"encoding/json"
"net/http"
)
For this project, common packages will include:

net/http — HTTP server and request handling
encoding/json — JSON encoding and decoding
database/sql — database access
log — logging
strconv — string/number conversions 3. Variables
Go can infer variable types.

name := "experiment-1"
accuracy := 0.94
Explicit typing is also possible.

var runID int 4. Structs
Structs are one of the most important Go concepts for this project.

They represent structured data.

type Run struct {
ID int `json:"id"`
Name string `json:"name"`
Accuracy float64 `json:"accuracy"`
}
This can represent both:

Data retrieved from PostgreSQL
JSON returned to React 5. Functions
func calculateSomething(value int) int {
return value \* 2
}
HTTP handler functions typically look like:

func getRuns(w http.ResponseWriter, r \*http.Request) {
// Query database
// Convert results to JSON
// Send response
} 6. Error Handling
Go does not normally use exceptions.

Functions commonly return an error as a second value.

result, err := doSomething()

if err != nil {
log.Println(err)
return
}
You will see this pattern constantly.

7. HTTP Handlers
   A basic endpoint looks like:

func helloHandler(w http.ResponseWriter, r \*http.Request) {
w.Header().Set("Content-Type", "application/json")

    json.NewEncoder(w).Encode(map[string]string{
        "message": "Hello",
    })

}
And it can be registered with:

http.HandleFunc("/api/hello", helloHandler) 8. JSON
React and Go will communicate using JSON.

Decode incoming JSON:

var run Run

err := json.NewDecoder(r.Body).Decode(&run)
Encode outgoing JSON:

json.NewEncoder(w).Encode(run) 9. PostgreSQL Queries
Go's standard database interface uses database/sql.

A query may eventually look like:

rows, err := db.Query(`    SELECT id, name, accuracy
    FROM runs
    WHERE accuracy >= $1`, minimumAccuracy)
PostgreSQL parameters use:

$1
$2
$3
instead of manually inserting values into SQL strings.

Always use parameters for user-provided values.

10. Querying One Row
    var run Run

err := db.QueryRow(
"SELECT id, name, accuracy FROM runs WHERE id = $1",
id,
).Scan(&run.ID, &run.Name, &run.Accuracy) 11. Inserting Data
\_, err := db.Exec(
"INSERT INTO runs (name, accuracy) VALUES ($1, $2)",
run.Name,
run.Accuracy,
) 12. REST Endpoints
The backend will probably eventually contain routes similar to:

GET /api/runs
GET /api/runs/{id}
POST /api/runs
PUT /api/runs/{id}
DELETE /api/runs/{id}

GET /api/reports/runs
React will call these endpoints with fetch().

Go Concepts Worth Learning
Focus on these first:

Variables and basic types
Structs
Functions
Slices
for loops
if statements
Error handling with err
JSON encoding and decoding
HTTP handlers
database/sql
PostgreSQL parameterized queries
Basic transactions
You probably do not need advanced Go topics such as:

Goroutines
Channels
Complex concurrency patterns
Reflection
Generics
Advanced interfaces
unless the project later gives you a specific reason to use them.

Next Steps
The next major development phase should focus on database design and backend integration.

A reasonable order is:

Finalize the relational schema
Create the PostgreSQL database
Create tables with primary and foreign keys
Add sample data
Connect Go to PostgreSQL
Implement the main CRUD API
Connect React to the CRUD API
Implement the reporting SQL queries
Build the report page
Add indexes, transactions, and other database features required by the course
Project Philosophy
Keep the frontend simple.

The most important parts of this project are:

Correct relational design
Good SQL
Useful joins and aggregate queries
Safe database access
Correct CRUD behavior
Appropriate indexes
Transactions where necessary
Clear backend organization
The application does not need to become a full production ML platform. The goal is to demonstrate strong database-backed application development while building something relevant to machine learning engineering.

export DATABASE_URL="postgres://postgres:%23CS348project@localhost:5432/ml_experiment_tracker?sslmode=disable"

## AI Usage

### AI Tools Used

ChatGPT was used as an AI-assisted development tool during this project.

### Tasks Assisted By AI

ChatGPT was used strictly as a supplementary reference within the course guidelines, while all core architecture, business logic, and database design were authored directly:

- **Assisting with project structure and UI design:** Exploring layout patterns for the REST API endpoints and React frontend components used to manage projects, experiments, models, datasets, and metrics.
- **Generating and improving code snippets:** Producing small reference snippets for Go and PostgreSQL integration using `pgx`, as well as refining isolated React API-fetching logic.
- **Writing SQL queries:** Drafting and refining reference SQL queries for CRUD operations, multi-table joins, and the experiment report.
- **Explaining programming concepts and error messages:** Clarifying unfamiliar Go and PostgreSQL error messages and reviewing general database concepts—such as indexing, transactions, isolation/concurrency behavior, and parameterized queries—before making independent design choices.
- **Debugging code:** Diagnosing backend runtime errors, SQL syntax issues, and API request/response mismatches during development.

### Verification, Documentation Review, and Modification of AI Output

All AI-generated suggestions were treated as unverified drafts and were reviewed, cross-checked against official documentation, and modified before use:

- **Cross-referencing official documentation:** Rather than relying solely on AI explanations, all syntax, driver usage, and database behaviors were verified against the official PostgreSQL, `pgx`, Go, and React documentation.
- **Ownership and justification of technical decisions:** No AI-generated code or design was copied without full comprehension. All relational schema decisions, indexing strategies, parameterized query implementations (for SQL injection protection), and transaction/isolation-level choices were independently evaluated, understood, and implemented so they can be fully explained and justified.
- **Live testing and authentic results:** Suggested SQL queries were executed directly against the live PostgreSQL database, and backend endpoints were tested independently prior to React integration. All CRUD state changes, query outputs, and experiment report results reflect genuine system execution with no fabricated data or screenshots.
- **Code modification and debugging:** Reference snippets were rewritten and adapted to fit the project's specific relational schema, Go package layout, and course requirements, with runtime issues resolved by inspecting application logs, PostgreSQL query outputs, and browser network requests.
