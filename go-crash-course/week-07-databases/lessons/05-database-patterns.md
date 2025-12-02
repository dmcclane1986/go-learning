# Lesson 5: Database Patterns

## Learning Objectives
- Implement the repository pattern
- Handle database migrations properly
- Manage connection pooling effectively
- Apply caching strategies

---

## Repository Pattern

Abstract database operations behind an interface:

```go
// domain/user.go
package domain

type User struct {
    ID        int
    Email     string
    Name      string
    CreatedAt time.Time
}

// UserRepository defines the interface
type UserRepository interface {
    FindByID(ctx context.Context, id int) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
    FindAll(ctx context.Context) ([]User, error)
    Create(ctx context.Context, user *User) error
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id int) error
}
```

```go
// repository/postgres/user.go
package postgres

type UserRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
    return &UserRepository{db: db}
}

func (r *UserRepository) FindByID(ctx context.Context, id int) (*domain.User, error) {
    var user domain.User
    err := r.db.QueryRowContext(ctx,
        "SELECT id, email, name, created_at FROM users WHERE id = $1",
        id,
    ).Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt)
    
    if err == sql.ErrNoRows {
        return nil, domain.ErrNotFound
    }
    return &user, err
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
    return r.db.QueryRowContext(ctx,
        "INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id, created_at",
        user.Email, user.Name,
    ).Scan(&user.ID, &user.CreatedAt)
}

// Implement other methods...
```

### Benefits

1. **Testability**: Easy to mock for unit tests
2. **Flexibility**: Swap database implementations
3. **Separation of concerns**: Domain logic separate from persistence
4. **Consistency**: Standardized data access patterns

---

## Database Migrations

### Using golang-migrate

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### Create Migrations

```bash
migrate create -ext sql -dir migrations -seq create_users_table
```

This creates:
- `migrations/000001_create_users_table.up.sql`
- `migrations/000001_create_users_table.down.sql`

```sql
-- 000001_create_users_table.up.sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);
```

```sql
-- 000001_create_users_table.down.sql
DROP TABLE IF EXISTS users;
```

### Run Migrations

```bash
# Apply all pending migrations
migrate -database "postgres://localhost/myapp?sslmode=disable" -path migrations up

# Rollback last migration
migrate -database "..." -path migrations down 1

# Go to specific version
migrate -database "..." -path migrations goto 3
```

### Embed Migrations in Go

```go
import (
    "embed"
    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/postgres"
    "github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func runMigrations(db *sql.DB) error {
    sourceDriver, err := iofs.New(migrationsFS, "migrations")
    if err != nil {
        return err
    }
    
    dbDriver, err := postgres.WithInstance(db, &postgres.Config{})
    if err != nil {
        return err
    }
    
    m, err := migrate.NewWithInstance("iofs", sourceDriver, "postgres", dbDriver)
    if err != nil {
        return err
    }
    
    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        return err
    }
    
    return nil
}
```

---

## Connection Pool Management

### Configuration

```go
func configureDB(db *sql.DB) {
    // Maximum open connections
    // Too low: Connection contention
    // Too high: Database overload
    db.SetMaxOpenConns(25)
    
    // Maximum idle connections
    // Tradeoff between connection reuse and memory
    db.SetMaxIdleConns(5)
    
    // Maximum lifetime
    // Helps with load balancing, prevents stale connections
    db.SetConnMaxLifetime(15 * time.Minute)
    
    // Maximum idle time
    // Closes idle connections sooner
    db.SetConnMaxIdleTime(5 * time.Minute)
}
```

### Health Checks

```go
func healthCheck(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        
        if err := db.PingContext(ctx); err != nil {
            w.WriteHeader(http.StatusServiceUnavailable)
            json.NewEncoder(w).Encode(map[string]string{
                "status": "unhealthy",
                "error":  err.Error(),
            })
            return
        }
        
        stats := db.Stats()
        json.NewEncoder(w).Encode(map[string]interface{}{
            "status":          "healthy",
            "open_connections": stats.OpenConnections,
            "in_use":          stats.InUse,
            "idle":            stats.Idle,
        })
    }
}
```

---

## Caching Patterns

### Cache-Aside (Lazy Loading)

```go
type CachedUserRepository struct {
    repo  domain.UserRepository
    cache Cache
    ttl   time.Duration
}

func (r *CachedUserRepository) FindByID(ctx context.Context, id int) (*domain.User, error) {
    // Try cache first
    key := fmt.Sprintf("user:%d", id)
    if cached, ok := r.cache.Get(key); ok {
        return cached.(*domain.User), nil
    }
    
    // Cache miss - fetch from database
    user, err := r.repo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    
    // Store in cache
    r.cache.Set(key, user, r.ttl)
    
    return user, nil
}

func (r *CachedUserRepository) Update(ctx context.Context, user *domain.User) error {
    // Update database
    if err := r.repo.Update(ctx, user); err != nil {
        return err
    }
    
    // Invalidate cache
    key := fmt.Sprintf("user:%d", user.ID)
    r.cache.Delete(key)
    
    return nil
}
```

### Write-Through Cache

```go
func (r *CachedUserRepository) Create(ctx context.Context, user *domain.User) error {
    // Write to database first
    if err := r.repo.Create(ctx, user); err != nil {
        return err
    }
    
    // Then write to cache
    key := fmt.Sprintf("user:%d", user.ID)
    r.cache.Set(key, user, r.ttl)
    
    return nil
}
```

### Simple In-Memory Cache

```go
type MemoryCache struct {
    mu    sync.RWMutex
    items map[string]cacheItem
}

type cacheItem struct {
    value     interface{}
    expiresAt time.Time
}

func NewMemoryCache() *MemoryCache {
    cache := &MemoryCache{
        items: make(map[string]cacheItem),
    }
    go cache.cleanupLoop()
    return cache
}

func (c *MemoryCache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    item, ok := c.items[key]
    if !ok || time.Now().After(item.expiresAt) {
        return nil, false
    }
    return item.value, true
}

func (c *MemoryCache) Set(key string, value interface{}, ttl time.Duration) {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    c.items[key] = cacheItem{
        value:     value,
        expiresAt: time.Now().Add(ttl),
    }
}

func (c *MemoryCache) Delete(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    delete(c.items, key)
}

func (c *MemoryCache) cleanupLoop() {
    ticker := time.NewTicker(time.Minute)
    for range ticker.C {
        c.mu.Lock()
        now := time.Now()
        for key, item := range c.items {
            if now.After(item.expiresAt) {
                delete(c.items, key)
            }
        }
        c.mu.Unlock()
    }
}
```

---

## Pagination Patterns

### Offset Pagination

```go
type PageResult struct {
    Items      []domain.User `json:"items"`
    Page       int           `json:"page"`
    PageSize   int           `json:"page_size"`
    TotalCount int64         `json:"total_count"`
    TotalPages int           `json:"total_pages"`
}

func (r *UserRepository) FindPaginated(ctx context.Context, page, pageSize int) (*PageResult, error) {
    offset := (page - 1) * pageSize
    
    // Get total count
    var total int64
    err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&total)
    if err != nil {
        return nil, err
    }
    
    // Get page of items
    rows, err := r.db.QueryContext(ctx,
        "SELECT id, email, name FROM users ORDER BY id LIMIT $1 OFFSET $2",
        pageSize, offset,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var users []domain.User
    for rows.Next() {
        var u domain.User
        rows.Scan(&u.ID, &u.Email, &u.Name)
        users = append(users, u)
    }
    
    totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
    
    return &PageResult{
        Items:      users,
        Page:       page,
        PageSize:   pageSize,
        TotalCount: total,
        TotalPages: totalPages,
    }, nil
}
```

### Cursor Pagination (Better for Large Datasets)

```go
type CursorResult struct {
    Items      []domain.User `json:"items"`
    NextCursor string        `json:"next_cursor,omitempty"`
    HasMore    bool          `json:"has_more"`
}

func (r *UserRepository) FindWithCursor(ctx context.Context, cursor string, limit int) (*CursorResult, error) {
    var lastID int
    if cursor != "" {
        // Decode cursor (base64 encoded ID)
        decoded, _ := base64.StdEncoding.DecodeString(cursor)
        lastID, _ = strconv.Atoi(string(decoded))
    }
    
    // Fetch limit+1 to check if there are more
    rows, err := r.db.QueryContext(ctx,
        "SELECT id, email, name FROM users WHERE id > $1 ORDER BY id LIMIT $2",
        lastID, limit+1,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var users []domain.User
    for rows.Next() {
        var u domain.User
        rows.Scan(&u.ID, &u.Email, &u.Name)
        users = append(users, u)
    }
    
    hasMore := len(users) > limit
    if hasMore {
        users = users[:limit]
    }
    
    var nextCursor string
    if hasMore && len(users) > 0 {
        lastUser := users[len(users)-1]
        nextCursor = base64.StdEncoding.EncodeToString([]byte(strconv.Itoa(lastUser.ID)))
    }
    
    return &CursorResult{
        Items:      users,
        NextCursor: nextCursor,
        HasMore:    hasMore,
    }, nil
}
```

---

## Exercises

### Exercise 5.1: Repository Implementation

Implement a complete repository for a Product entity:
1. Define the domain model and interface
2. Implement PostgreSQL repository
3. Add caching layer
4. Write tests using mocks

### Exercise 5.2: Migrations

Create a migration sequence for an e-commerce schema:
1. Users table
2. Products table
3. Orders table (references users)
4. Order items table (references orders and products)

Include rollback scripts.

### Exercise 5.3: Pagination API

Build an API endpoint that supports:
1. Both offset and cursor pagination
2. Sorting by multiple fields
3. Filtering by various criteria
4. Consistent response format

---

## Key Takeaways

1. **Repository pattern**: Abstract persistence behind interfaces
2. **Migrations**: Version control your schema
3. **Connection pools**: Configure appropriately for your load
4. **Caching**: Understand cache invalidation patterns
5. **Pagination**: Use cursors for large datasets

---

## Week 7 Complete!

You now understand:
- Go's database/sql package
- Transactions and their patterns
- Query builders and ORMs
- Repository pattern and migrations
- Caching and pagination

---

## Next Week
[Week 8: Advanced Language Features →](../week-08-advanced/lessons/01-generics.md)

