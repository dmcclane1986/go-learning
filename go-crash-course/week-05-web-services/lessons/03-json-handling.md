# Lesson 3: JSON Handling

## Learning Objectives
- Encode and decode JSON
- Use struct tags effectively
- Handle errors gracefully
- Work with dynamic JSON

---

## 1. Basic Encoding/Decoding

```go
type User struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
}

// Encode to JSON
user := User{ID: 1, Name: "Alice"}
data, err := json.Marshal(user)
// {"id":1,"name":"Alice","email":"","created_at":"0001-01-01T00:00:00Z"}

// Decode from JSON
var user User
err := json.Unmarshal(data, &user)
```

## 2. Struct Tags

```go
type User struct {
    ID        int    `json:"id"`               // Rename
    Name      string `json:"name,omitempty"`   // Omit if empty
    Password  string `json:"-"`                // Never include
    Internal  string `json:",omitempty"`       // Keep name, omit empty
    Count     int    `json:"count,string"`     // Encode as string
}
```

## 3. Request/Response Helpers

```go
// Decode request body
func decodeJSON[T any](r *http.Request) (T, error) {
    var v T
    if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
        return v, fmt.Errorf("invalid JSON: %w", err)
    }
    return v, nil
}

// Encode response
func respondJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

// Error response
type ErrorResponse struct {
    Error   string `json:"error"`
    Code    string `json:"code,omitempty"`
    Details any    `json:"details,omitempty"`
}

func respondError(w http.ResponseWriter, status int, message string) {
    respondJSON(w, status, ErrorResponse{Error: message})
}
```

## 4. Validation

```go
type CreateUserRequest struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}

func (r CreateUserRequest) Validate() error {
    if r.Name == "" {
        return errors.New("name is required")
    }
    if !strings.Contains(r.Email, "@") {
        return errors.New("invalid email")
    }
    return nil
}

// In handler
func createUser(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondError(w, http.StatusBadRequest, "invalid JSON")
        return
    }
    
    if err := req.Validate(); err != nil {
        respondError(w, http.StatusBadRequest, err.Error())
        return
    }
    
    // Create user...
}
```

## 5. Dynamic JSON

```go
// Unknown structure
var data map[string]interface{}
json.Unmarshal(jsonBytes, &data)

// Access nested values
name := data["user"].(map[string]interface{})["name"].(string)

// json.RawMessage for delayed parsing
type Response struct {
    Type string          `json:"type"`
    Data json.RawMessage `json:"data"`
}

var resp Response
json.Unmarshal(jsonBytes, &resp)

switch resp.Type {
case "user":
    var user User
    json.Unmarshal(resp.Data, &user)
case "product":
    var product Product
    json.Unmarshal(resp.Data, &product)
}
```

## 6. Custom Marshaling

```go
type Status int

const (
    StatusPending Status = iota
    StatusActive
    StatusComplete
)

func (s Status) MarshalJSON() ([]byte, error) {
    var str string
    switch s {
    case StatusPending:
        str = "pending"
    case StatusActive:
        str = "active"
    case StatusComplete:
        str = "complete"
    }
    return json.Marshal(str)
}

func (s *Status) UnmarshalJSON(data []byte) error {
    var str string
    if err := json.Unmarshal(data, &str); err != nil {
        return err
    }
    switch str {
    case "pending":
        *s = StatusPending
    case "active":
        *s = StatusActive
    case "complete":
        *s = StatusComplete
    default:
        return fmt.Errorf("unknown status: %s", str)
    }
    return nil
}
```

## 7. Handler Example

```go
func usersHandler(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        users := getUsers()
        respondJSON(w, http.StatusOK, users)
        
    case http.MethodPost:
        var req CreateUserRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            respondError(w, http.StatusBadRequest, "invalid JSON")
            return
        }
        
        if err := req.Validate(); err != nil {
            respondError(w, http.StatusBadRequest, err.Error())
            return
        }
        
        user := createUser(req)
        respondJSON(w, http.StatusCreated, user)
        
    default:
        w.WriteHeader(http.StatusMethodNotAllowed)
    }
}
```

## Key Takeaways

1. **Use struct tags** for JSON field names
2. **omitempty** removes zero values from output
3. **Validate after decoding** - JSON decoder won't
4. **Use encoder/decoder** for streams
5. **Custom marshal/unmarshal** for complex types

