# Stage 3 Database Concepts

## SQL Injection Protection

The application protects database queries from SQL injection by using
parameterized SQL queries through the Go pgx PostgreSQL driver.

User-provided values are never concatenated directly into SQL strings.

For example:

```go
db.Exec(
    ctx,
    `
    DELETE FROM experiments
    WHERE experiment_id = $1
    `,
    id,
)
```
