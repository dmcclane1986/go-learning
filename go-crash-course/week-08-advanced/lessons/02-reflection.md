# Lesson 2: Reflection in Go

## Learning Objectives
- Understand what reflection is and when to use it
- Use reflect.Type and reflect.Value
- Implement practical reflection patterns
- Know the performance implications

---

## What is Reflection?

Reflection allows a program to examine and modify its own structure and behavior at runtime. Go's `reflect` package provides this capability.

### When to Use Reflection

- Implementing generic serialization (JSON, XML, etc.)
- Building ORMs that map structs to database tables
- Creating validation frameworks
- Writing test utilities
- Implementing dependency injection

### When NOT to Use Reflection

- When you know the types at compile time
- For performance-critical code
- When generics can solve the problem
- Just because it seems clever

---

## reflect.Type and reflect.Value

The two core types:

```go
import "reflect"

func examine(x interface{}) {
    t := reflect.TypeOf(x)  // Static type information
    v := reflect.ValueOf(x) // Runtime value
    
    fmt.Printf("Type: %v\n", t)
    fmt.Printf("Kind: %v\n", t.Kind())
    fmt.Printf("Value: %v\n", v)
}

examine(42)        // Type: int, Kind: int, Value: 42
examine("hello")   // Type: string, Kind: string, Value: hello
examine([]int{1})  // Type: []int, Kind: slice, Value: [1]
```

---

## Types vs Kinds

```go
type MyInt int

var x MyInt = 42

t := reflect.TypeOf(x)
fmt.Println(t.Name())   // "MyInt" - the type name
fmt.Println(t.Kind())   // "int" - the underlying kind
fmt.Println(t.String()) // "main.MyInt" - full type string
```

### Available Kinds

```go
reflect.Invalid
reflect.Bool
reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64
reflect.Uint, reflect.Uint8, ...
reflect.Float32, reflect.Float64
reflect.Complex64, reflect.Complex128
reflect.Array
reflect.Chan
reflect.Func
reflect.Interface
reflect.Map
reflect.Pointer (or reflect.Ptr)
reflect.Slice
reflect.String
reflect.Struct
reflect.UnsafePointer
```

---

## Examining Structs

```go
type User struct {
    ID        int       `json:"id" db:"user_id"`
    Name      string    `json:"name" db:"user_name"`
    Email     string    `json:"email" validate:"required,email"`
    CreatedAt time.Time `json:"created_at"`
}

func examineStruct(x interface{}) {
    t := reflect.TypeOf(x)
    
    // Handle pointer to struct
    if t.Kind() == reflect.Ptr {
        t = t.Elem()
    }
    
    if t.Kind() != reflect.Struct {
        fmt.Println("Not a struct")
        return
    }
    
    fmt.Printf("Struct: %s\n", t.Name())
    fmt.Printf("Fields: %d\n\n", t.NumField())
    
    for i := 0; i < t.NumField(); i++ {
        field := t.Field(i)
        fmt.Printf("Field: %s\n", field.Name)
        fmt.Printf("  Type: %v\n", field.Type)
        fmt.Printf("  Tag:  %s\n", field.Tag)
        fmt.Printf("  JSON: %s\n", field.Tag.Get("json"))
        fmt.Printf("  DB:   %s\n", field.Tag.Get("db"))
        fmt.Println()
    }
}
```

---

## Reading and Setting Values

### Reading Values

```go
func readValues(x interface{}) {
    v := reflect.ValueOf(x)
    
    // Handle pointer
    if v.Kind() == reflect.Ptr {
        v = v.Elem()
    }
    
    if v.Kind() != reflect.Struct {
        return
    }
    
    for i := 0; i < v.NumField(); i++ {
        field := v.Field(i)
        fmt.Printf("%s = %v\n", v.Type().Field(i).Name, field.Interface())
    }
}

user := User{ID: 1, Name: "Alice", Email: "alice@example.com"}
readValues(user)
```

### Setting Values

To modify values, you must pass a pointer:

```go
func setField(obj interface{}, fieldName string, value interface{}) error {
    v := reflect.ValueOf(obj)
    
    // Must be a pointer
    if v.Kind() != reflect.Ptr {
        return errors.New("must pass a pointer")
    }
    
    v = v.Elem()
    if v.Kind() != reflect.Struct {
        return errors.New("must be a struct")
    }
    
    field := v.FieldByName(fieldName)
    if !field.IsValid() {
        return fmt.Errorf("field %s not found", fieldName)
    }
    if !field.CanSet() {
        return fmt.Errorf("field %s cannot be set", fieldName)
    }
    
    newValue := reflect.ValueOf(value)
    if field.Type() != newValue.Type() {
        return fmt.Errorf("type mismatch: %v vs %v", field.Type(), newValue.Type())
    }
    
    field.Set(newValue)
    return nil
}

// Usage
user := &User{}
setField(user, "Name", "Bob")
setField(user, "Email", "bob@example.com")
```

---

## Practical Example: Struct Validation

```go
type Validator struct{}

func (v *Validator) Validate(obj interface{}) []string {
    var errors []string
    
    val := reflect.ValueOf(obj)
    if val.Kind() == reflect.Ptr {
        val = val.Elem()
    }
    
    typ := val.Type()
    
    for i := 0; i < typ.NumField(); i++ {
        field := typ.Field(i)
        value := val.Field(i)
        
        tag := field.Tag.Get("validate")
        if tag == "" {
            continue
        }
        
        rules := strings.Split(tag, ",")
        for _, rule := range rules {
            if err := v.validateRule(field.Name, value, rule); err != "" {
                errors = append(errors, err)
            }
        }
    }
    
    return errors
}

func (v *Validator) validateRule(fieldName string, value reflect.Value, rule string) string {
    switch rule {
    case "required":
        if v.isEmpty(value) {
            return fmt.Sprintf("%s is required", fieldName)
        }
    case "email":
        if value.Kind() == reflect.String {
            email := value.String()
            if !strings.Contains(email, "@") {
                return fmt.Sprintf("%s must be a valid email", fieldName)
            }
        }
    }
    
    // Handle min:N, max:N, etc.
    if strings.HasPrefix(rule, "min:") {
        min, _ := strconv.Atoi(strings.TrimPrefix(rule, "min:"))
        if value.Kind() == reflect.String && len(value.String()) < min {
            return fmt.Sprintf("%s must be at least %d characters", fieldName, min)
        }
    }
    
    return ""
}

func (v *Validator) isEmpty(value reflect.Value) bool {
    switch value.Kind() {
    case reflect.String:
        return value.String() == ""
    case reflect.Int, reflect.Int64:
        return value.Int() == 0
    case reflect.Slice, reflect.Map:
        return value.Len() == 0
    case reflect.Ptr, reflect.Interface:
        return value.IsNil()
    }
    return false
}

// Usage
type RegisterRequest struct {
    Username string `validate:"required,min:3"`
    Email    string `validate:"required,email"`
    Password string `validate:"required,min:8"`
}

req := RegisterRequest{Username: "ab", Email: "invalid", Password: "short"}
validator := &Validator{}
errors := validator.Validate(req)
// ["Username must be at least 3 characters", "Email must be a valid email", ...]
```

---

## Practical Example: Struct to Map

```go
func StructToMap(obj interface{}) map[string]interface{} {
    result := make(map[string]interface{})
    
    val := reflect.ValueOf(obj)
    if val.Kind() == reflect.Ptr {
        val = val.Elem()
    }
    
    typ := val.Type()
    
    for i := 0; i < typ.NumField(); i++ {
        field := typ.Field(i)
        value := val.Field(i)
        
        // Skip unexported fields
        if !field.IsExported() {
            continue
        }
        
        // Use JSON tag name if available
        name := field.Name
        if jsonTag := field.Tag.Get("json"); jsonTag != "" {
            parts := strings.Split(jsonTag, ",")
            if parts[0] != "-" {
                name = parts[0]
            } else {
                continue // Skip fields with json:"-"
            }
        }
        
        result[name] = value.Interface()
    }
    
    return result
}

// Usage
user := User{ID: 1, Name: "Alice", Email: "alice@example.com"}
m := StructToMap(user)
// map[id:1 name:Alice email:alice@example.com created_at:...]
```

---

## Calling Methods Dynamically

```go
type Calculator struct{}

func (c *Calculator) Add(a, b int) int { return a + b }
func (c *Calculator) Multiply(a, b int) int { return a * b }

func CallMethod(obj interface{}, methodName string, args ...interface{}) ([]interface{}, error) {
    v := reflect.ValueOf(obj)
    method := v.MethodByName(methodName)
    
    if !method.IsValid() {
        return nil, fmt.Errorf("method %s not found", methodName)
    }
    
    // Convert args to reflect.Value
    in := make([]reflect.Value, len(args))
    for i, arg := range args {
        in[i] = reflect.ValueOf(arg)
    }
    
    // Call the method
    results := method.Call(in)
    
    // Convert results back to interface{}
    out := make([]interface{}, len(results))
    for i, result := range results {
        out[i] = result.Interface()
    }
    
    return out, nil
}

// Usage
calc := &Calculator{}
result, _ := CallMethod(calc, "Add", 5, 3)
fmt.Println(result[0]) // 8
```

---

## Performance Considerations

Reflection is slow compared to direct access:

```go
// Direct access: ~1ns
user.Name = "Alice"

// Reflection: ~100-200ns
reflect.ValueOf(&user).Elem().FieldByName("Name").SetString("Alice")
```

### Optimization: Cache Type Information

```go
type FieldInfo struct {
    Index int
    Type  reflect.Type
}

var typeCache = make(map[reflect.Type]map[string]FieldInfo)
var typeCacheMu sync.RWMutex

func getFieldInfo(t reflect.Type, fieldName string) (FieldInfo, bool) {
    typeCacheMu.RLock()
    if fields, ok := typeCache[t]; ok {
        if info, ok := fields[fieldName]; ok {
            typeCacheMu.RUnlock()
            return info, true
        }
    }
    typeCacheMu.RUnlock()
    
    // Cache miss - build cache
    typeCacheMu.Lock()
    defer typeCacheMu.Unlock()
    
    if typeCache[t] == nil {
        typeCache[t] = make(map[string]FieldInfo)
        for i := 0; i < t.NumField(); i++ {
            field := t.Field(i)
            typeCache[t][field.Name] = FieldInfo{Index: i, Type: field.Type}
        }
    }
    
    info, ok := typeCache[t][fieldName]
    return info, ok
}
```

---

## Exercises

### Exercise 2.1: Deep Copy

Implement a deep copy function using reflection:

```go
func DeepCopy(src interface{}) interface{}
```

Should handle structs, slices, maps, and pointers.

### Exercise 2.2: Config Loader

Create a config loader that reads environment variables into a struct:

```go
type Config struct {
    Port     int    `env:"PORT" default:"8080"`
    Host     string `env:"HOST" default:"localhost"`
    Debug    bool   `env:"DEBUG" default:"false"`
    Database string `env:"DATABASE_URL" required:"true"`
}

func LoadConfig(cfg interface{}) error
```

### Exercise 2.3: Simple ORM

Implement basic ORM operations using reflection:

```go
func BuildInsertSQL(obj interface{}) (string, []interface{})
func BuildUpdateSQL(obj interface{}, id int) (string, []interface{})
func ScanRow(row *sql.Row, dest interface{}) error
```

---

## Key Takeaways

1. **reflect.TypeOf**: Get type information
2. **reflect.ValueOf**: Get value information
3. **Kind vs Type**: Kind is underlying type (int), Type is specific (MyInt)
4. **Must pass pointer**: To modify values with reflection
5. **Performance**: Cache type information when possible
6. **Use sparingly**: Prefer generics or interfaces when possible

---

## Next Lesson
[Code Generation →](./03-code-generation.md)

