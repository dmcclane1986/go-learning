# Lesson 1: database/sql Fundamentals

## Learning Objectives
- Understand Go's database/sql package design
- Connect to databases and manage connection pools
- Execute queries and handle results
- Use prepared statements effectively

---

## The database/sql Philosophy

Go's `database/sql` package provides a generic interface around SQL databases. Key design principles:

1. **Driver-agnostic**: Same API for PostgreSQL, MySQL, SQLite, etc.
2. **Connection pooling**: Built-in, automatic
3. **Safe by design**: Encourages parameterized queries
4. **Explicit over implicit**: You handle scanning results

### Python Comparison

| Python | Go |
|--------|-----|
| SQLAlchemy, psycopg2, etc. | `database/sql` + driver |
| ORMs are common | Raw SQL is idiomatic |
| Connection per request | Connection pool |
| Cursor-based iteration | Row scanning |

---

## Installing a Driver

The `database/sql` package requires a driver:

```bash
# PostgreSQL
go get github.com/lib/pq

# MySQL
go get github.com/go-sql-driver/mysql

# SQLite
go get github.com/mattn/go-sqlite3
```

---

## Connecting to a Database

```go
package main

import (
    "database/sql"
    "log"
    
    _ "github.com/lib/pq"              // PostgreSQL driver
    // _ "github.com/go-sql-driver/mysql" // MySQL driver
    // _ "github.com/mattn/go-sqlite3"    // SQLite driver
)

func main() {
    // PostgreSQL
    connStr := "host=localhost port=5432 user=postgres password=secret dbname=myapp sslmode=disable"
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()
    
    // Verify connection
    if err := db.Ping(); err != nil {
        log.Fatal("Cannot connect to database:", err)
    }
    
    log.Println("Connected to database!")
}
```

### Important: sql.Open Doesn't Connect!

`sql.Open()` only validates the connection string. It doesn't actually connect until you call a method. Always `Ping()` to verify:

```go
db, err := sql.Open("postgres", connStr)
if err != nil {
    log.Fatal(err) // Only catches invalid connection string
}

// This actually connects
if err := db.Ping(); err != nil {
    log.Fatal(err) // Catches connection failures
}
```

---

## Connection Pool Configuration

```go
db, _ := sql.Open("postgres", connStr)

// Maximum open connections
db.SetMaxOpenConns(25)

// Maximum idle connections
db.SetMaxIdleConns(5)

// Maximum lifetime of connections
db.SetConnMaxLifetime(5 * time.Minute)

// Maximum idle time
db.SetConnMaxIdleTime(1 * time.Minute)
```

### When to Configure

- **High traffic**: Increase `MaxOpenConns`
- **Serverless/Lambda**: Lower `MaxIdleConns` and `ConnMaxLifetime`
- **Long-running queries**: Increase `ConnMaxLifetime`

---

## Executing Queries

### Query for Multiple Rows

```go
func getUsers(db *sql.DB) ([]User, error) {
    rows, err := db.Query("SELECT id, name, email FROM users")
    if err != nil {
        return nil, err
    }
    defer rows.Close() // ALWAYS close rows!
    
    var users []User
    for rows.Next() {
        var u User
        if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
            return nil, err
        }
        users = append(users, u)
    }
    
    // Check for errors from iteration
    if err := rows.Err(); err != nil {
        return nil, err
    }
    
    return users, nil
}
```

### Query for Single Row

```go
func getUserByID(db *sql.DB, id int) (*User, error) {
    var u User
    err := db.QueryRow("SELECT id, name, email FROM users WHERE id = $1", id).
        Scan(&u.ID, &u.Name, &u.Email)
    
    if err == sql.ErrNoRows {
        return nil, nil // Not found
    }
    if err != nil {
        return nil, err
    }
    
    return &u, nil
}
```

### Execute Without Results (INSERT, UPDATE, DELETE)

```go
func createUser(db *sql.DB, name, email string) (int64, error) {
    result, err := db.Exec(
        "INSERT INTO users (name, email) VALUES ($1, $2)",
        name, email,
    )
    if err != nil {
        return 0, err
    }
    
    // Get inserted ID (PostgreSQL uses RETURNING, so this might not work)
    id, err := result.LastInsertId()
    if err != nil {
        return 0, err
    }
    
    return id, nil
}

// PostgreSQL: Use RETURNING
func createUserPostgres(db *sql.DB, name, email string) (int64, error) {
    var id int64
    err := db.QueryRow(
        "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
        name, email,
    ).Scan(&id)
    
    return id, err
}
```

---

## Parameterized Queries (CRUCIAL!)

**NEVER** concatenate user input into queries:

```go
// WRONG - SQL INJECTION VULNERABILITY!
query := fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", userInput)
db.Query(query) // Attacker can inject: ' OR '1'='1

// CORRECT - Parameterized query
db.Query("SELECT * FROM users WHERE name = $1", userInput)
```

### Placeholder Syntax by Database

| Database | Placeholder |
|----------|-------------|
| PostgreSQL | `$1`, `$2`, `$3` |
| MySQL | `?`, `?`, `?` |
| SQLite | `?`, `?`, `?` or `$1`, `$2` |

---

## Prepared Statements

For repeated queries, prepare once:

```go
// Prepare statement (do this once at startup)
stmt, err := db.Prepare("SELECT id, name FROM users WHERE department = $1")
if err != nil {
    log.Fatal(err)
}
defer stmt.Close()

// Use multiple times
for _, dept := range departments {
    rows, err := stmt.Query(dept)
    if err != nil {
        continue
    }
    // Process rows...
    rows.Close()
}
```

### When to Use Prepared Statements

- **Use**: Same query executed many times with different parameters
- **Skip**: One-off queries, dynamic queries with varying structure

---

## Handling NULL Values

NULL values require special handling:

```go
// Option 1: Use sql.NullXxx types
type User struct {
    ID        int
    Name      string
    Email     sql.NullString // Can be NULL
    Phone     sql.NullString
    CreatedAt sql.NullTime
}

func scanUser(row *sql.Row) (*User, error) {
    var u User
    err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.CreatedAt)
    if err != nil {
        return nil, err
    }
    return &u, nil
}

// Using the value
if u.Email.Valid {
    fmt.Println("Email:", u.Email.String)
} else {
    fmt.Println("Email: not set")
}
```

```go
// Option 2: Use pointers
type User struct {
    ID    int
    Name  string
    Email *string // nil if NULL
}

func scanUser(row *sql.Row) (*User, error) {
    var u User
    err := row.Scan(&u.ID, &u.Name, &u.Email)
    if err != nil {
        return nil, err
    }
    return &u, nil
}

// Using the value
if u.Email != nil {
    fmt.Println("Email:", *u.Email)
}
```

---

## Context for Timeouts

Use context for query timeouts:

```go
func getUserWithTimeout(ctx context.Context, db *sql.DB, id int) (*User, error) {
    // Create timeout context
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    
    var u User
    err := db.QueryRowContext(ctx, "SELECT id, name FROM users WHERE id = $1", id).
        Scan(&u.ID, &u.Name)
    
    if err == context.DeadlineExceeded {
        return nil, fmt.Errorf("query timed out")
    }
    return &u, err
}
```

### Context Variants

All database methods have context versions:

| Without Context | With Context |
|-----------------|--------------|
| `db.Query()` | `db.QueryContext(ctx, ...)` |
| `db.QueryRow()` | `db.QueryRowContext(ctx, ...)` |
| `db.Exec()` | `db.ExecContext(ctx, ...)` |
| `db.Prepare()` | `db.PrepareContext(ctx, ...)` |

---

## Exercises

### Exercise 1.1: Connect and Query

1. Install SQLite: `go get github.com/mattn/go-sqlite3`
2. Connect to an in-memory SQLite database
3. Create a `users` table
4. Insert 3 users
5. Query all users and print them

### Exercise 1.2: Parameterized Queries

Implement these functions safely:
```go
func FindUserByEmail(db *sql.DB, email string) (*User, error)
func UpdateUserName(db *sql.DB, id int, name string) error
func DeleteUser(db *sql.DB, id int) error
```

### Exercise 1.3: NULL Handling

Create a table with optional fields:
```sql
CREATE TABLE products (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,     -- nullable
    price REAL,          -- nullable
    created_at TIMESTAMP
);
```

Write Go code to insert and query products, properly handling NULL values.

---

## Key Takeaways

1. **sql.Open doesn't connect**: Always `Ping()` to verify
2. **Always close rows**: Use `defer rows.Close()`
3. **Check rows.Err()**: Errors can occur during iteration
4. **NEVER concatenate user input**: Use parameterized queries
5. **Use context**: For timeouts and cancellation
6. **Handle NULLs**: Use `sql.NullXxx` or pointers

---

## Next Lesson
[Transactions →](./02-transactions.md)

