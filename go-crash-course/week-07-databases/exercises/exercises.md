# Week 7 Exercises: Data Persistence & Databases

## Exercise 7.1: Basic SQL Operations

Using `database/sql` with SQLite, implement a contact manager:

```go
package main

type Contact struct {
    ID        int
    FirstName string
    LastName  string
    Email     string
    Phone     string
    CreatedAt time.Time
}

// Implement these functions
func CreateTable(db *sql.DB) error
func AddContact(db *sql.DB, contact *Contact) error
func GetContact(db *sql.DB, id int) (*Contact, error)
func ListContacts(db *sql.DB) ([]Contact, error)
func UpdateContact(db *sql.DB, contact *Contact) error
func DeleteContact(db *sql.DB, id int) error
func SearchContacts(db *sql.DB, query string) ([]Contact, error) // Search by name or email
```

Requirements:
- Use parameterized queries
- Handle NULL values appropriately
- Implement proper error handling

---

## Exercise 7.2: Transactions

Implement an inventory management system with atomic operations:

```go
type Product struct {
    ID       int
    Name     string
    Price    float64
    Quantity int
}

type Order struct {
    ID         int
    CustomerID int
    Items      []OrderItem
    Total      float64
    Status     string
    CreatedAt  time.Time
}

type OrderItem struct {
    ProductID int
    Quantity  int
    Price     float64
}

// Implement with proper transaction handling
func PlaceOrder(db *sql.DB, customerID int, items []OrderItem) (*Order, error) {
    // Should:
    // 1. Verify all products exist and have sufficient quantity
    // 2. Calculate total
    // 3. Create order record
    // 4. Create order item records
    // 5. Decrease product quantities
    // All in a single transaction!
}

func CancelOrder(db *sql.DB, orderID int) error {
    // Should:
    // 1. Mark order as cancelled
    // 2. Restore product quantities
    // In a transaction
}
```

Test scenarios:
- Successful order
- Insufficient quantity (should rollback)
- Product not found (should rollback)
- Concurrent orders for same product

---

## Exercise 7.3: sqlx and Query Building

Using sqlx and squirrel, implement a flexible search API:

```go
type UserFilter struct {
    Name        string
    Email       string
    Role        string
    MinAge      int
    MaxAge      int
    Active      *bool
    CreatedFrom *time.Time
    CreatedTo   *time.Time
    SortBy      string // "name", "email", "created_at"
    SortOrder   string // "asc", "desc"
    Page        int
    PageSize    int
}

type SearchResult struct {
    Users      []User
    TotalCount int64
    Page       int
    PageSize   int
    TotalPages int
}

func SearchUsers(db *sqlx.DB, filter UserFilter) (*SearchResult, error) {
    // Build dynamic query based on provided filters
    // Include pagination
    // Return total count for pagination UI
}
```

Requirements:
- All filters are optional
- Combine filters with AND
- Use parameterized queries (no SQL injection!)
- Include proper pagination

---

## Exercise 7.4: GORM Relationships

Model a blog system with GORM:

```go
type Author struct {
    gorm.Model
    Name     string
    Email    string
    Bio      string
    Posts    []Post
    Socials  []SocialLink
}

type Post struct {
    gorm.Model
    Title       string
    Slug        string
    Content     string
    Published   bool
    PublishedAt *time.Time
    AuthorID    uint
    Author      Author
    Tags        []Tag `gorm:"many2many:post_tags;"`
    Comments    []Comment
}

type Tag struct {
    gorm.Model
    Name  string
    Slug  string
    Posts []Post `gorm:"many2many:post_tags;"`
}

type Comment struct {
    gorm.Model
    Content  string
    PostID   uint
    Post     Post
    AuthorID uint
    Author   Author
    ParentID *uint
    Parent   *Comment
    Replies  []Comment `gorm:"foreignKey:ParentID"`
}

type SocialLink struct {
    gorm.Model
    Platform string
    URL      string
    AuthorID uint
}
```

Implement:
```go
// Create a new post with tags (create new tags if they don't exist)
func CreatePost(db *gorm.DB, authorID uint, title, content string, tagNames []string) (*Post, error)

// Get post with author, tags, and comments (with nested replies)
func GetPostWithDetails(db *gorm.DB, slug string) (*Post, error)

// Get all posts by tag with pagination
func GetPostsByTag(db *gorm.DB, tagSlug string, page, pageSize int) ([]Post, int64, error)

// Get author's posts with comment counts
func GetAuthorPosts(db *gorm.DB, authorID uint) ([]PostWithStats, error)

type PostWithStats struct {
    Post
    CommentCount int
}
```

---

## Exercise 7.5: Repository Pattern

Implement a complete repository pattern for a task management system:

```go
// domain/task.go
package domain

type Task struct {
    ID          int
    Title       string
    Description string
    Status      TaskStatus
    Priority    Priority
    DueDate     *time.Time
    AssigneeID  *int
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type TaskStatus string
const (
    StatusTodo       TaskStatus = "todo"
    StatusInProgress TaskStatus = "in_progress"
    StatusDone       TaskStatus = "done"
)

type Priority string
const (
    PriorityLow    Priority = "low"
    PriorityMedium Priority = "medium"
    PriorityHigh   Priority = "high"
)

type TaskFilter struct {
    Status     *TaskStatus
    Priority   *Priority
    AssigneeID *int
    DueBefore  *time.Time
    DueAfter   *time.Time
}

type TaskRepository interface {
    Create(ctx context.Context, task *Task) error
    FindByID(ctx context.Context, id int) (*Task, error)
    FindAll(ctx context.Context, filter TaskFilter) ([]Task, error)
    Update(ctx context.Context, task *Task) error
    Delete(ctx context.Context, id int) error
    UpdateStatus(ctx context.Context, id int, status TaskStatus) error
    GetOverdueTasks(ctx context.Context) ([]Task, error)
}
```

Implement:
1. PostgreSQL/SQLite repository
2. In-memory repository (for testing)
3. Cached repository wrapper
4. Unit tests using mock repository

---

## Exercise 7.6: Migrations

Create a migration sequence for a SaaS application:

```
migrations/
├── 000001_create_organizations.up.sql
├── 000001_create_organizations.down.sql
├── 000002_create_users.up.sql
├── 000002_create_users.down.sql
├── 000003_create_projects.up.sql
├── 000003_create_projects.down.sql
├── 000004_add_user_roles.up.sql
├── 000004_add_user_roles.down.sql
└── 000005_create_audit_log.up.sql
└── 000005_create_audit_log.down.sql
```

Requirements:
- Organizations have many users and projects
- Users belong to one organization
- Users have roles (admin, member, viewer)
- Projects belong to organizations
- Audit log tracks all changes

Include:
- Proper indexes
- Foreign key constraints
- Timestamps (created_at, updated_at)
- Soft deletes where appropriate

Write a Go function to run migrations on startup:
```go
func RunMigrations(db *sql.DB) error
```

---

## Solutions

<details>
<summary>Click to reveal Exercise 7.1 Solution (partial)</summary>

```go
func CreateTable(db *sql.DB) error {
    _, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS contacts (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            first_name TEXT NOT NULL,
            last_name TEXT NOT NULL,
            email TEXT,
            phone TEXT,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP
        )
    `)
    return err
}

func AddContact(db *sql.DB, contact *Contact) error {
    result, err := db.Exec(`
        INSERT INTO contacts (first_name, last_name, email, phone)
        VALUES (?, ?, ?, ?)
    `, contact.FirstName, contact.LastName, contact.Email, contact.Phone)
    if err != nil {
        return err
    }
    
    id, err := result.LastInsertId()
    if err != nil {
        return err
    }
    contact.ID = int(id)
    
    return nil
}

func SearchContacts(db *sql.DB, query string) ([]Contact, error) {
    searchPattern := "%" + query + "%"
    rows, err := db.Query(`
        SELECT id, first_name, last_name, email, phone, created_at
        FROM contacts
        WHERE first_name LIKE ? OR last_name LIKE ? OR email LIKE ?
        ORDER BY last_name, first_name
    `, searchPattern, searchPattern, searchPattern)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var contacts []Contact
    for rows.Next() {
        var c Contact
        var email, phone sql.NullString
        err := rows.Scan(&c.ID, &c.FirstName, &c.LastName, &email, &phone, &c.CreatedAt)
        if err != nil {
            return nil, err
        }
        if email.Valid {
            c.Email = email.String
        }
        if phone.Valid {
            c.Phone = phone.String
        }
        contacts = append(contacts, c)
    }
    
    return contacts, rows.Err()
}
```
</details>

<details>
<summary>Click to reveal Exercise 7.2 Solution (partial)</summary>

```go
func PlaceOrder(db *sql.DB, customerID int, items []OrderItem) (*Order, error) {
    tx, err := db.Begin()
    if err != nil {
        return nil, err
    }
    defer tx.Rollback()
    
    // Verify products and calculate total
    var total float64
    for i, item := range items {
        var available int
        var price float64
        err := tx.QueryRow(
            "SELECT quantity, price FROM products WHERE id = $1",
            item.ProductID,
        ).Scan(&available, &price)
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("product %d not found", item.ProductID)
        }
        if err != nil {
            return nil, err
        }
        
        if available < item.Quantity {
            return nil, fmt.Errorf("insufficient stock for product %d", item.ProductID)
        }
        
        items[i].Price = price
        total += price * float64(item.Quantity)
    }
    
    // Create order
    var orderID int
    err = tx.QueryRow(`
        INSERT INTO orders (customer_id, total, status, created_at)
        VALUES ($1, $2, 'pending', NOW())
        RETURNING id
    `, customerID, total).Scan(&orderID)
    if err != nil {
        return nil, err
    }
    
    // Create order items and update inventory
    for _, item := range items {
        _, err = tx.Exec(`
            INSERT INTO order_items (order_id, product_id, quantity, price)
            VALUES ($1, $2, $3, $4)
        `, orderID, item.ProductID, item.Quantity, item.Price)
        if err != nil {
            return nil, err
        }
        
        _, err = tx.Exec(`
            UPDATE products SET quantity = quantity - $1 WHERE id = $2
        `, item.Quantity, item.ProductID)
        if err != nil {
            return nil, err
        }
    }
    
    if err := tx.Commit(); err != nil {
        return nil, err
    }
    
    return &Order{
        ID:         orderID,
        CustomerID: customerID,
        Items:      items,
        Total:      total,
        Status:     "pending",
    }, nil
}
```
</details>

