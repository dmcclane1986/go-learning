# Lesson 4: GORM - Go ORM

## Learning Objectives
- Understand when to use an ORM vs raw SQL
- Use GORM for common database operations
- Define models and relationships
- Handle migrations

---

## What is GORM?

GORM is Go's most popular ORM (Object-Relational Mapping). It provides:

- Automatic table creation/migration
- CRUD operations without SQL
- Relationship management
- Hooks (callbacks)
- Soft deletes

### When to Use GORM

| Use GORM | Use Raw SQL |
|----------|-------------|
| Rapid development | Complex queries |
| Standard CRUD apps | Performance critical |
| Relationships needed | Full SQL control |
| Migration management | Existing schema |

---

## Installation

```bash
go get -u gorm.io/gorm
go get -u gorm.io/driver/postgres
# or
go get -u gorm.io/driver/sqlite
go get -u gorm.io/driver/mysql
```

---

## Connecting

```go
package main

import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

func main() {
    dsn := "host=localhost user=postgres password=secret dbname=myapp port=5432 sslmode=disable"
    
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Info), // Log SQL
    })
    if err != nil {
        log.Fatal(err)
    }
    
    // Get underlying *sql.DB for connection pool config
    sqlDB, _ := db.DB()
    sqlDB.SetMaxOpenConns(25)
    sqlDB.SetMaxIdleConns(5)
}
```

---

## Defining Models

```go
type User struct {
    ID        uint           `gorm:"primaryKey"`
    Name      string         `gorm:"size:100;not null"`
    Email     string         `gorm:"uniqueIndex;size:255"`
    Age       int            `gorm:"default:18"`
    Active    bool           `gorm:"default:true"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index"` // Soft delete support
}

// Custom table name
func (User) TableName() string {
    return "app_users"
}
```

### Common GORM Tags

| Tag | Purpose |
|-----|---------|
| `primaryKey` | Primary key |
| `unique` | Unique constraint |
| `uniqueIndex` | Unique index |
| `index` | Non-unique index |
| `size:100` | Column size |
| `not null` | NOT NULL constraint |
| `default:value` | Default value |
| `column:name` | Custom column name |
| `type:varchar(100)` | Explicit SQL type |

---

## Auto Migration

```go
// Create/update tables based on models
db.AutoMigrate(&User{}, &Post{}, &Comment{})

// Check if migration is needed
if !db.Migrator().HasTable(&User{}) {
    db.Migrator().CreateTable(&User{})
}

// Add column if missing
if !db.Migrator().HasColumn(&User{}, "phone") {
    db.Migrator().AddColumn(&User{}, "phone")
}
```

### Migration Limitations

AutoMigrate will:
- Create tables
- Add missing columns
- Add missing indexes

AutoMigrate will NOT:
- Delete columns
- Change column types
- Drop tables

For production, use a proper migration tool like `golang-migrate`.

---

## CRUD Operations

### Create

```go
// Single record
user := User{Name: "Alice", Email: "alice@example.com"}
result := db.Create(&user)
// user.ID is now set

if result.Error != nil {
    log.Println("Error:", result.Error)
}
fmt.Println("Rows affected:", result.RowsAffected)

// Batch create
users := []User{
    {Name: "Bob", Email: "bob@example.com"},
    {Name: "Charlie", Email: "charlie@example.com"},
}
db.Create(&users)

// Create with selected fields only
db.Select("Name", "Email").Create(&user)

// Skip certain fields
db.Omit("Age").Create(&user)
```

### Read

```go
// Find by primary key
var user User
db.First(&user, 1)                // id = 1
db.First(&user, "id = ?", 1)      // explicit condition

// Find all
var users []User
db.Find(&users)

// Where conditions
db.Where("name = ?", "Alice").First(&user)
db.Where("name LIKE ?", "%ali%").Find(&users)
db.Where("age > ? AND active = ?", 18, true).Find(&users)

// Struct conditions
db.Where(&User{Name: "Alice", Active: true}).Find(&users)

// Map conditions
db.Where(map[string]interface{}{"name": "Alice", "active": true}).Find(&users)

// Not conditions
db.Not("name = ?", "Alice").Find(&users)

// Or conditions
db.Where("name = ?", "Alice").Or("name = ?", "Bob").Find(&users)

// Select specific columns
db.Select("name", "email").Find(&users)

// Order, Limit, Offset
db.Order("created_at desc").Limit(10).Offset(20).Find(&users)

// Count
var count int64
db.Model(&User{}).Where("active = ?", true).Count(&count)
```

### Update

```go
// Update single field
db.Model(&user).Update("name", "Alice Updated")

// Update multiple fields
db.Model(&user).Updates(User{Name: "Alice", Age: 25})
// OR
db.Model(&user).Updates(map[string]interface{}{"name": "Alice", "age": 25})

// Update all matching
db.Model(&User{}).Where("active = ?", false).Update("active", true)

// Increment/Decrement
db.Model(&user).Update("age", gorm.Expr("age + ?", 1))
```

### Delete

```go
// Delete by primary key
db.Delete(&User{}, 1)

// Delete with conditions
db.Where("active = ?", false).Delete(&User{})

// Soft delete (if DeletedAt field exists)
db.Delete(&user) // Sets deleted_at, doesn't remove row

// Hard delete (bypass soft delete)
db.Unscoped().Delete(&user)

// Find soft deleted
db.Unscoped().Where("id = ?", 1).Find(&user)
```

---

## Relationships

### One-to-Many

```go
type User struct {
    ID    uint
    Name  string
    Posts []Post // Has many posts
}

type Post struct {
    ID     uint
    Title  string
    Body   string
    UserID uint // Foreign key
    User   User // Belongs to user
}

// Create with association
user := User{
    Name: "Alice",
    Posts: []Post{
        {Title: "First Post", Body: "Content..."},
        {Title: "Second Post", Body: "More content..."},
    },
}
db.Create(&user)

// Preload (eager loading)
var users []User
db.Preload("Posts").Find(&users)

// Nested preload
db.Preload("Posts.Comments").Find(&users)
```

### Many-to-Many

```go
type Post struct {
    ID   uint
    Title string
    Tags []Tag `gorm:"many2many:post_tags;"`
}

type Tag struct {
    ID   uint
    Name string
}

// Create with tags
post := Post{
    Title: "Go Tutorial",
    Tags: []Tag{
        {Name: "golang"},
        {Name: "programming"},
    },
}
db.Create(&post)

// Add tag to existing post
db.Model(&post).Association("Tags").Append(&Tag{Name: "tutorial"})

// Remove tag
db.Model(&post).Association("Tags").Delete(&tag)

// Replace all tags
db.Model(&post).Association("Tags").Replace([]Tag{{Name: "new"}})
```

---

## Hooks

Execute code at lifecycle points:

```go
type User struct {
    ID       uint
    Name     string
    Password string
}

// Before create
func (u *User) BeforeCreate(tx *gorm.DB) error {
    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), 14)
    if err != nil {
        return err
    }
    u.Password = string(hashedPassword)
    return nil
}

// After create
func (u *User) AfterCreate(tx *gorm.DB) error {
    // Send welcome email
    return sendWelcomeEmail(u.Email)
}

// Before update
func (u *User) BeforeUpdate(tx *gorm.DB) error {
    // Validate
    if u.Name == "" {
        return errors.New("name cannot be empty")
    }
    return nil
}

// Available hooks:
// BeforeSave, AfterSave
// BeforeCreate, AfterCreate
// BeforeUpdate, AfterUpdate
// BeforeDelete, AfterDelete
// AfterFind
```

---

## Transactions

```go
// Simple transaction
err := db.Transaction(func(tx *gorm.DB) error {
    if err := tx.Create(&user).Error; err != nil {
        return err
    }
    
    if err := tx.Create(&post).Error; err != nil {
        return err
    }
    
    return nil // Commit
})

// Manual transaction
tx := db.Begin()
defer func() {
    if r := recover(); r != nil {
        tx.Rollback()
    }
}()

if err := tx.Create(&user).Error; err != nil {
    tx.Rollback()
    return err
}

if err := tx.Create(&post).Error; err != nil {
    tx.Rollback()
    return err
}

tx.Commit()
```

---

## Raw SQL

When GORM syntax isn't enough:

```go
// Raw query
var users []User
db.Raw("SELECT * FROM users WHERE age > ?", 18).Scan(&users)

// Raw exec
db.Exec("UPDATE users SET active = ? WHERE last_login < ?", false, cutoff)

// Named arguments
db.Raw("SELECT * FROM users WHERE name = @name AND age = @age", 
    sql.Named("name", "Alice"), 
    sql.Named("age", 25)).Scan(&users)
```

---

## Exercises

### Exercise 4.1: Blog Models

Create GORM models for a blog:
- User (has many Posts)
- Post (belongs to User, has many Comments, many-to-many Tags)
- Comment (belongs to Post and User)
- Tag (many-to-many Posts)

Include appropriate indexes and constraints.

### Exercise 4.2: Hooks

Implement hooks to:
1. Hash user passwords before save
2. Validate post title length
3. Update post count on user after creating post

### Exercise 4.3: Complex Query

Using GORM, implement a search function that:
1. Filters posts by author, date range, and tags
2. Paginates results
3. Includes comment count
4. Orders by creation date or popularity

---

## Key Takeaways

1. **GORM accelerates development**: Great for standard CRUD
2. **Know the limitations**: Complex queries may need raw SQL
3. **AutoMigrate is for dev**: Use proper migrations in production
4. **Preload wisely**: Eager loading can cause N+1 issues
5. **Use hooks carefully**: Don't put business logic in hooks

---

## Next Lesson
[Database Patterns →](./05-database-patterns.md)

