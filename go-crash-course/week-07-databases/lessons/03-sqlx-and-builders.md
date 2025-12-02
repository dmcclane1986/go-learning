# Lesson 3: Query Builders & sqlx

## Learning Objectives
- Use sqlx for enhanced database operations
- Scan directly into structs
- Build queries safely and dynamically
- Choose the right tool for the job

---

## Why sqlx?

`database/sql` is powerful but verbose. `sqlx` adds convenience:

| database/sql | sqlx |
|--------------|------|
| Scan field by field | Scan into structs |
| Manual row iteration | Get/Select helpers |
| No named parameters | Named parameter support |
| Error-prone ordering | Struct tag mapping |

---

## Installing sqlx

```bash
go get github.com/jmoiron/sqlx
```

---

## Basic sqlx Usage

### Connecting

```go
import (
    "github.com/jmoiron/sqlx"
    _ "github.com/lib/pq"
)

func main() {
    db, err := sqlx.Connect("postgres", "postgres://localhost/mydb?sslmode=disable")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()
    
    // sqlx.DB embeds *sql.DB, so all standard methods work
    db.SetMaxOpenConns(25)
}
```

### Struct Mapping

```go
type User struct {
    ID        int       `db:"id"`
    Name      string    `db:"name"`
    Email     string    `db:"email"`
    CreatedAt time.Time `db:"created_at"`
}
```

---

## Query Methods

### Get - Single Row into Struct

```go
// database/sql way
func getUser(db *sql.DB, id int) (*User, error) {
    var u User
    err := db.QueryRow("SELECT id, name, email, created_at FROM users WHERE id = $1", id).
        Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
    return &u, err
}

// sqlx way
func getUser(db *sqlx.DB, id int) (*User, error) {
    var u User
    err := db.Get(&u, "SELECT * FROM users WHERE id = $1", id)
    return &u, err
}
```

### Select - Multiple Rows into Slice

```go
// database/sql way
func getUsers(db *sql.DB) ([]User, error) {
    rows, err := db.Query("SELECT id, name, email, created_at FROM users")
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var users []User
    for rows.Next() {
        var u User
        if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
            return nil, err
        }
        users = append(users, u)
    }
    return users, rows.Err()
}

// sqlx way
func getUsers(db *sqlx.DB) ([]User, error) {
    var users []User
    err := db.Select(&users, "SELECT * FROM users")
    return users, err
}
```

---

## Named Queries

Instead of positional parameters:

```go
// Positional (hard to maintain)
db.Exec(`INSERT INTO users (name, email, role, department) 
         VALUES ($1, $2, $3, $4)`, name, email, role, dept)

// Named parameters
user := User{
    Name:       "Alice",
    Email:      "alice@example.com",
    Role:       "admin",
    Department: "Engineering",
}

_, err := db.NamedExec(`INSERT INTO users (name, email, role, department) 
                        VALUES (:name, :email, :role, :department)`, user)
```

### Named Query with Maps

```go
params := map[string]interface{}{
    "name":   "Alice",
    "email":  "alice@example.com",
    "active": true,
}

var users []User
db.NamedSelect(&users, 
    `SELECT * FROM users WHERE name = :name AND active = :active`, 
    params)
```

---

## In Queries

Handle `WHERE x IN (...)` safely:

```go
// Problem: Can't use slice directly
ids := []int{1, 2, 3, 4, 5}

// sqlx.In expands the slice
query, args, err := sqlx.In("SELECT * FROM users WHERE id IN (?)", ids)
if err != nil {
    return err
}

// Rebind for your database
query = db.Rebind(query)

var users []User
err = db.Select(&users, query, args...)
```

---

## Query Builders

For dynamic queries, consider a query builder:

### squirrel

```bash
go get github.com/Masterminds/squirrel
```

```go
import sq "github.com/Masterminds/squirrel"

func searchUsers(db *sqlx.DB, filters UserFilters) ([]User, error) {
    // Start building query
    builder := sq.Select("*").From("users").PlaceholderFormat(sq.Dollar)
    
    // Add conditions dynamically
    if filters.Name != "" {
        builder = builder.Where(sq.Like{"name": "%" + filters.Name + "%"})
    }
    if filters.Role != "" {
        builder = builder.Where(sq.Eq{"role": filters.Role})
    }
    if filters.Active != nil {
        builder = builder.Where(sq.Eq{"active": *filters.Active})
    }
    if filters.MinAge > 0 {
        builder = builder.Where(sq.GtOrEq{"age": filters.MinAge})
    }
    
    // Add ordering and pagination
    builder = builder.OrderBy("created_at DESC").Limit(uint64(filters.Limit))
    
    // Generate SQL
    sql, args, err := builder.ToSql()
    if err != nil {
        return nil, err
    }
    
    var users []User
    err = db.Select(&users, sql, args...)
    return users, err
}
```

### Complex Queries with squirrel

```go
// Join query
query := sq.Select("u.id", "u.name", "COUNT(o.id) as order_count").
    From("users u").
    LeftJoin("orders o ON o.user_id = u.id").
    GroupBy("u.id", "u.name").
    Having(sq.Gt{"COUNT(o.id)": 5}).
    PlaceholderFormat(sq.Dollar)

sql, args, _ := query.ToSql()
// SELECT u.id, u.name, COUNT(o.id) as order_count 
// FROM users u 
// LEFT JOIN orders o ON o.user_id = u.id 
// GROUP BY u.id, u.name 
// HAVING COUNT(o.id) > $1

// Insert with returning
query := sq.Insert("users").
    Columns("name", "email").
    Values("Alice", "alice@example.com").
    Suffix("RETURNING id").
    PlaceholderFormat(sq.Dollar)
```

---

## sqlc - Type-Safe SQL

For compile-time checked SQL, try sqlc:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

### Define Schema (schema.sql)
```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
```

### Define Queries (queries.sql)
```sql
-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: ListUsers :many
SELECT * FROM users ORDER BY name;

-- name: CreateUser :one
INSERT INTO users (name, email) VALUES ($1, $2) RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;
```

### Configure (sqlc.yaml)
```yaml
version: "2"
sql:
  - engine: "postgresql"
    queries: "queries.sql"
    schema: "schema.sql"
    gen:
      go:
        package: "db"
        out: "db"
```

### Generate
```bash
sqlc generate
```

### Use Generated Code
```go
queries := db.New(conn)

// Type-safe, auto-complete friendly
user, err := queries.GetUser(ctx, 123)
users, err := queries.ListUsers(ctx)
newUser, err := queries.CreateUser(ctx, db.CreateUserParams{
    Name:  "Alice",
    Email: "alice@example.com",
})
```

---

## Choosing the Right Tool

| Scenario | Tool |
|----------|------|
| Simple queries, learning | `database/sql` |
| Struct scanning, named params | `sqlx` |
| Dynamic filters, complex queries | `squirrel` |
| Type safety, compile-time checks | `sqlc` |
| Full ORM features | `GORM` (see next lesson) |

### Decision Tree

```
Do you need compile-time SQL validation?
├── Yes → sqlc
└── No
    └── Are queries mostly dynamic?
        ├── Yes → squirrel + sqlx
        └── No
            └── Do you want struct scanning?
                ├── Yes → sqlx
                └── No → database/sql
```

---

## Performance Considerations

### Prepared Statements

```go
// sqlx supports prepared statements
stmt, err := db.Preparex("SELECT * FROM users WHERE id = $1")
defer stmt.Close()

var user User
err = stmt.Get(&user, 123)
```

### Bulk Operations

```go
// Named batch insert
users := []User{
    {Name: "Alice", Email: "alice@example.com"},
    {Name: "Bob", Email: "bob@example.com"},
}

_, err := db.NamedExec(`INSERT INTO users (name, email) VALUES (:name, :email)`, users)
```

---

## Exercises

### Exercise 3.1: sqlx Basics

Rewrite Week 5's task store using sqlx:
1. Use `Get` for single task retrieval
2. Use `Select` for listing tasks
3. Use `NamedExec` for creating tasks

### Exercise 3.2: Dynamic Search

Using squirrel, implement a search endpoint that filters tasks by:
- Title (partial match)
- Priority (exact match)
- Completed status
- Date range

Generate safe, parameterized SQL.

### Exercise 3.3: sqlc Generation

1. Define a schema for a blog (posts, comments, tags)
2. Write queries for CRUD operations
3. Generate Go code
4. Implement a simple API using generated code

---

## Key Takeaways

1. **sqlx**: Easier struct scanning, named parameters
2. **squirrel**: Safe dynamic query building
3. **sqlc**: Compile-time type safety
4. **Choose based on needs**: No one-size-fits-all
5. **Keep it simple**: Don't over-engineer

---

## Next Lesson
[ORMs: GORM →](./04-gorm.md)

