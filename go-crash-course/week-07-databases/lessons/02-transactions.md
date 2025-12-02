# Lesson 2: Transactions in Go

## Learning Objectives
- Understand ACID properties
- Use transactions for atomic operations
- Handle rollbacks properly
- Implement transaction patterns

---

## Why Transactions?

Transactions ensure data integrity when multiple operations must succeed or fail together.

### ACID Properties

- **Atomicity**: All operations succeed or none do
- **Consistency**: Database stays in valid state
- **Isolation**: Concurrent transactions don't interfere
- **Durability**: Committed changes persist

---

## Basic Transaction Pattern

```go
func TransferMoney(db *sql.DB, fromID, toID int, amount float64) error {
    // Begin transaction
    tx, err := db.Begin()
    if err != nil {
        return fmt.Errorf("begin transaction: %w", err)
    }
    
    // ALWAYS ensure cleanup
    defer func() {
        if err != nil {
            tx.Rollback() // Rollback on error
        }
    }()
    
    // Deduct from source account
    _, err = tx.Exec(
        "UPDATE accounts SET balance = balance - $1 WHERE id = $2",
        amount, fromID,
    )
    if err != nil {
        return fmt.Errorf("deduct from source: %w", err)
    }
    
    // Add to destination account
    _, err = tx.Exec(
        "UPDATE accounts SET balance = balance + $1 WHERE id = $2",
        amount, toID,
    )
    if err != nil {
        return fmt.Errorf("add to destination: %w", err)
    }
    
    // Commit transaction
    if err = tx.Commit(); err != nil {
        return fmt.Errorf("commit: %w", err)
    }
    
    return nil
}
```

---

## Transaction Helper Pattern

Create a reusable transaction wrapper:

```go
// TxFn is a function that runs within a transaction
type TxFn func(tx *sql.Tx) error

// WithTransaction runs fn within a transaction
func WithTransaction(db *sql.DB, fn TxFn) error {
    tx, err := db.Begin()
    if err != nil {
        return err
    }
    
    defer func() {
        if p := recover(); p != nil {
            tx.Rollback()
            panic(p) // Re-throw panic after rollback
        }
    }()
    
    err = fn(tx)
    if err != nil {
        tx.Rollback()
        return err
    }
    
    return tx.Commit()
}

// Usage
err := WithTransaction(db, func(tx *sql.Tx) error {
    if _, err := tx.Exec("INSERT INTO orders ..."); err != nil {
        return err
    }
    if _, err := tx.Exec("UPDATE inventory ..."); err != nil {
        return err
    }
    return nil
})
```

---

## Transaction with Context

```go
func WithTransactionContext(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
    tx, err := db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    
    defer func() {
        if p := recover(); p != nil {
            tx.Rollback()
            panic(p)
        }
    }()
    
    if err := fn(tx); err != nil {
        tx.Rollback()
        return err
    }
    
    return tx.Commit()
}
```

---

## Transaction Isolation Levels

```go
func HighIsolationTransaction(ctx context.Context, db *sql.DB) error {
    tx, err := db.BeginTx(ctx, &sql.TxOptions{
        Isolation: sql.LevelSerializable, // Highest isolation
        ReadOnly:  false,
    })
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Operations...
    
    return tx.Commit()
}
```

### Isolation Levels

| Level | Description | Use Case |
|-------|-------------|----------|
| `LevelDefault` | Database default | General use |
| `LevelReadUncommitted` | See uncommitted changes | Rarely used |
| `LevelReadCommitted` | See only committed | Most applications |
| `LevelRepeatableRead` | Consistent reads | Reports |
| `LevelSerializable` | Full isolation | Financial transactions |

---

## Read-Only Transactions

Optimize for read operations:

```go
tx, err := db.BeginTx(ctx, &sql.TxOptions{
    ReadOnly: true,
})
```

Benefits:
- Database can optimize for reads
- Prevents accidental writes
- Better performance for complex reports

---

## Common Transaction Mistakes

### 1. Not Handling Rollback

```go
// BAD: Rollback might not happen
func bad(db *sql.DB) error {
    tx, _ := db.Begin()
    
    if err := step1(tx); err != nil {
        return err // Transaction left open!
    }
    
    return tx.Commit()
}

// GOOD: Always rollback on error
func good(db *sql.DB) error {
    tx, err := db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback() // No-op if already committed
    
    if err := step1(tx); err != nil {
        return err
    }
    
    return tx.Commit()
}
```

### 2. Using db Instead of tx

```go
// BAD: Using db inside transaction
func bad(db *sql.DB) error {
    tx, _ := db.Begin()
    defer tx.Rollback()
    
    tx.Exec("INSERT INTO orders ...")
    db.Exec("UPDATE inventory ...") // NOT in transaction!
    
    return tx.Commit()
}

// GOOD: Use tx for all operations
func good(db *sql.DB) error {
    tx, _ := db.Begin()
    defer tx.Rollback()
    
    tx.Exec("INSERT INTO orders ...")
    tx.Exec("UPDATE inventory ...") // In transaction
    
    return tx.Commit()
}
```

### 3. Long-Running Transactions

```go
// BAD: Transaction spans network call
func bad(tx *sql.Tx, url string) error {
    tx.Exec("UPDATE ...")
    
    resp, _ := http.Get(url) // Network call holds transaction!
    // Process response...
    
    return tx.Commit()
}

// GOOD: Keep transactions short
func good(db *sql.DB, url string) error {
    // Do network call first
    resp, _ := http.Get(url)
    data := processResponse(resp)
    
    // Then do transaction
    tx, _ := db.Begin()
    defer tx.Rollback()
    
    tx.Exec("UPDATE ...", data)
    return tx.Commit()
}
```

---

## Real-World Example: Order Processing

```go
type Order struct {
    ID         int
    CustomerID int
    Items      []OrderItem
    Total      float64
}

type OrderItem struct {
    ProductID int
    Quantity  int
    Price     float64
}

func CreateOrder(ctx context.Context, db *sql.DB, order *Order) error {
    tx, err := db.BeginTx(ctx, nil)
    if err != nil {
        return fmt.Errorf("begin: %w", err)
    }
    defer tx.Rollback()
    
    // 1. Create order
    err = tx.QueryRowContext(ctx,
        `INSERT INTO orders (customer_id, total, created_at) 
         VALUES ($1, $2, NOW()) 
         RETURNING id`,
        order.CustomerID, order.Total,
    ).Scan(&order.ID)
    if err != nil {
        return fmt.Errorf("insert order: %w", err)
    }
    
    // 2. Create order items and update inventory
    for _, item := range order.Items {
        // Insert order item
        _, err = tx.ExecContext(ctx,
            `INSERT INTO order_items (order_id, product_id, quantity, price) 
             VALUES ($1, $2, $3, $4)`,
            order.ID, item.ProductID, item.Quantity, item.Price,
        )
        if err != nil {
            return fmt.Errorf("insert item: %w", err)
        }
        
        // Decrease inventory
        result, err := tx.ExecContext(ctx,
            `UPDATE products 
             SET stock = stock - $1 
             WHERE id = $2 AND stock >= $1`,
            item.Quantity, item.ProductID,
        )
        if err != nil {
            return fmt.Errorf("update stock: %w", err)
        }
        
        rows, _ := result.RowsAffected()
        if rows == 0 {
            return fmt.Errorf("insufficient stock for product %d", item.ProductID)
        }
    }
    
    // 3. Update customer stats
    _, err = tx.ExecContext(ctx,
        `UPDATE customers 
         SET total_orders = total_orders + 1, 
             total_spent = total_spent + $1 
         WHERE id = $2`,
        order.Total, order.CustomerID,
    )
    if err != nil {
        return fmt.Errorf("update customer: %w", err)
    }
    
    return tx.Commit()
}
```

---

## Savepoints (Advanced)

For partial rollbacks within a transaction:

```go
func ProcessBatchWithSavepoints(tx *sql.Tx, items []Item) error {
    for i, item := range items {
        // Create savepoint
        _, err := tx.Exec(fmt.Sprintf("SAVEPOINT item_%d", i))
        if err != nil {
            return err
        }
        
        // Try to process item
        if err := processItem(tx, item); err != nil {
            // Rollback to savepoint (not entire transaction)
            tx.Exec(fmt.Sprintf("ROLLBACK TO SAVEPOINT item_%d", i))
            log.Printf("Skipping item %d: %v", i, err)
            continue
        }
        
        // Release savepoint
        tx.Exec(fmt.Sprintf("RELEASE SAVEPOINT item_%d", i))
    }
    
    return nil
}
```

---

## Exercises

### Exercise 2.1: Transaction Helper

Implement a transaction helper that:
1. Accepts a context
2. Sets a timeout
3. Handles panics
4. Returns wrapped errors

### Exercise 2.2: Bank Transfer

Implement a complete bank transfer system:
1. Check sufficient funds
2. Deduct from source
3. Add to destination
4. Log the transfer

Handle these error cases:
- Source account not found
- Insufficient funds
- Destination account not found

### Exercise 2.3: Batch Insert

Implement a batch insert function that:
1. Inserts multiple records in a transaction
2. Returns the number of successful inserts
3. Continues on individual failures (using savepoints)
4. Commits if at least 50% succeed

---

## Key Takeaways

1. **Always defer rollback**: It's a no-op after commit
2. **Use tx, not db**: Inside transactions, use the transaction object
3. **Keep transactions short**: Don't hold during network calls
4. **Consider isolation levels**: Higher = safer but slower
5. **Use context**: For timeouts and cancellation

---

## Next Lesson
[Query Builders & sqlx →](./03-sqlx-and-builders.md)

