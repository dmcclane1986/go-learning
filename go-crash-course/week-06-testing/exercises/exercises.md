# Week 6 Exercises: Testing & Professional Tooling

## Exercise 6.1: Table-Driven Tests

Write comprehensive table-driven tests for this string utility package:

```go
package stringutil

// Reverse returns the reversed string
func Reverse(s string) string {
    runes := []rune(s)
    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
    return string(runes)
}

// IsPalindrome checks if a string is a palindrome
func IsPalindrome(s string) bool {
    s = strings.ToLower(s)
    return s == Reverse(s)
}

// WordCount returns the number of words in a string
func WordCount(s string) int {
    if strings.TrimSpace(s) == "" {
        return 0
    }
    return len(strings.Fields(s))
}
```

Create tests covering:
- Normal cases
- Edge cases (empty strings, single characters)
- Unicode characters
- Whitespace handling

---

## Exercise 6.2: Mocking Interfaces

Given this weather service:

```go
package weather

type WeatherAPI interface {
    GetCurrentTemp(city string) (float64, error)
    GetForecast(city string, days int) ([]DayForecast, error)
}

type DayForecast struct {
    Date     string
    High     float64
    Low      float64
    Humidity int
}

type WeatherService struct {
    api WeatherAPI
}

func NewWeatherService(api WeatherAPI) *WeatherService {
    return &WeatherService{api: api}
}

func (s *WeatherService) IsGoodDayForPicnic(city string) (bool, error) {
    temp, err := s.api.GetCurrentTemp(city)
    if err != nil {
        return false, err
    }
    // Good day: 20-28°C
    return temp >= 20 && temp <= 28, nil
}

func (s *WeatherService) GetWeekSummary(city string) (string, error) {
    forecast, err := s.api.GetForecast(city, 7)
    if err != nil {
        return "", err
    }
    
    var avgHigh float64
    for _, day := range forecast {
        avgHigh += day.High
    }
    avgHigh /= float64(len(forecast))
    
    return fmt.Sprintf("7-day average high: %.1f°C", avgHigh), nil
}
```

Create mock implementations and test:
1. `IsGoodDayForPicnic` returns true when temp is 20-28
2. `IsGoodDayForPicnic` returns false when too hot/cold
3. `IsGoodDayForPicnic` returns error when API fails
4. `GetWeekSummary` calculates correct average

---

## Exercise 6.3: HTTP Handler Tests

Test this API handler:

```go
package api

import (
    "encoding/json"
    "net/http"
    "strconv"
)

type Calculator struct{}

type CalcRequest struct {
    A  float64 `json:"a"`
    B  float64 `json:"b"`
    Op string  `json:"op"`
}

type CalcResponse struct {
    Result float64 `json:"result,omitempty"`
    Error  string  `json:"error,omitempty"`
}

func (c *Calculator) HandleCalculate(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        respondError(w, http.StatusMethodNotAllowed, "POST required")
        return
    }
    
    var req CalcRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondError(w, http.StatusBadRequest, "Invalid JSON")
        return
    }
    
    var result float64
    switch req.Op {
    case "add":
        result = req.A + req.B
    case "sub":
        result = req.A - req.B
    case "mul":
        result = req.A * req.B
    case "div":
        if req.B == 0 {
            respondError(w, http.StatusBadRequest, "Division by zero")
            return
        }
        result = req.A / req.B
    default:
        respondError(w, http.StatusBadRequest, "Unknown operation")
        return
    }
    
    respondJSON(w, http.StatusOK, CalcResponse{Result: result})
}
```

Write tests using `httptest` for:
1. All four operations
2. Invalid method (GET)
3. Invalid JSON
4. Division by zero
5. Unknown operation

---

## Exercise 6.4: Benchmarking

Benchmark and compare these slice operations:

```go
package sliceutil

// Contains checks if slice contains element (linear search)
func Contains(slice []int, elem int) bool {
    for _, v := range slice {
        if v == elem {
            return true
        }
    }
    return false
}

// ContainsMap uses a map for O(1) lookup
func ContainsMap(m map[int]bool, elem int) bool {
    return m[elem]
}

// CreateMap creates a lookup map from a slice
func CreateMap(slice []int) map[int]bool {
    m := make(map[int]bool)
    for _, v := range slice {
        m[v] = true
    }
    return m
}
```

Write benchmarks that:
1. Compare linear search vs map lookup for different slice sizes
2. Include the cost of creating the map
3. Find the break-even point (when is map faster?)

---

## Exercise 6.5: Test Coverage

Achieve 100% test coverage for this package:

```go
package auth

import (
    "errors"
    "time"
)

var (
    ErrInvalidToken  = errors.New("invalid token")
    ErrExpiredToken  = errors.New("token expired")
    ErrUserNotFound  = errors.New("user not found")
)

type User struct {
    ID       string
    Username string
    Role     string
}

type Token struct {
    UserID    string
    ExpiresAt time.Time
}

type AuthService struct {
    users  map[string]*User
    tokens map[string]*Token
}

func NewAuthService() *AuthService {
    return &AuthService{
        users:  make(map[string]*User),
        tokens: make(map[string]*Token),
    }
}

func (s *AuthService) AddUser(user *User) {
    s.users[user.ID] = user
}

func (s *AuthService) CreateToken(userID string, duration time.Duration) (string, error) {
    if _, ok := s.users[userID]; !ok {
        return "", ErrUserNotFound
    }
    
    tokenID := generateID()
    s.tokens[tokenID] = &Token{
        UserID:    userID,
        ExpiresAt: time.Now().Add(duration),
    }
    return tokenID, nil
}

func (s *AuthService) ValidateToken(tokenID string) (*User, error) {
    token, ok := s.tokens[tokenID]
    if !ok {
        return nil, ErrInvalidToken
    }
    
    if time.Now().After(token.ExpiresAt) {
        delete(s.tokens, tokenID)
        return nil, ErrExpiredToken
    }
    
    user, ok := s.users[token.UserID]
    if !ok {
        return nil, ErrUserNotFound
    }
    
    return user, nil
}

func (s *AuthService) RevokeToken(tokenID string) {
    delete(s.tokens, tokenID)
}

func generateID() string {
    return fmt.Sprintf("tok_%d", time.Now().UnixNano())
}
```

Run with `go test -cover` and ensure all branches are covered.

---

## Exercise 6.6: Profiling

Profile and optimize this code:

```go
package profile

import (
    "regexp"
    "strings"
)

// ProcessText cleans and processes text
func ProcessText(texts []string) []string {
    var results []string
    
    for _, text := range texts {
        // Remove extra whitespace
        re := regexp.MustCompile(`\s+`)
        text = re.ReplaceAllString(text, " ")
        
        // Convert to lowercase
        text = strings.ToLower(text)
        
        // Remove punctuation
        re2 := regexp.MustCompile(`[^\w\s]`)
        text = re2.ReplaceAllString(text, "")
        
        // Trim
        text = strings.TrimSpace(text)
        
        if text != "" {
            results = append(results, text)
        }
    }
    
    return results
}
```

1. Write a benchmark
2. Profile with `go test -cpuprofile=cpu.prof -bench=.`
3. Identify the bottleneck
4. Optimize and show the improvement

---

## Solutions

<details>
<summary>Click to reveal Exercise 6.1 Solution</summary>

```go
func TestReverse(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
    }{
        {"normal", "hello", "olleh"},
        {"empty", "", ""},
        {"single", "a", "a"},
        {"palindrome", "racecar", "racecar"},
        {"unicode", "Hello, 世界", "界世 ,olleH"},
        {"spaces", "  ab  ", "  ba  "},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Reverse(tt.input)
            if result != tt.expected {
                t.Errorf("Reverse(%q) = %q; want %q", tt.input, result, tt.expected)
            }
        })
    }
}

func TestWordCount(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected int
    }{
        {"normal", "hello world", 2},
        {"empty", "", 0},
        {"whitespace only", "   ", 0},
        {"extra spaces", "  hello   world  ", 2},
        {"single word", "hello", 1},
        {"newlines", "hello\nworld", 2},
        {"tabs", "hello\tworld", 2},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := WordCount(tt.input)
            if result != tt.expected {
                t.Errorf("WordCount(%q) = %d; want %d", tt.input, result, tt.expected)
            }
        })
    }
}
```
</details>

<details>
<summary>Click to reveal Exercise 6.4 Solution</summary>

```go
func BenchmarkContains(b *testing.B) {
    sizes := []int{10, 100, 1000, 10000}
    
    for _, size := range sizes {
        slice := make([]int, size)
        for i := range slice {
            slice[i] = i
        }
        target := size - 1 // Worst case: last element
        
        b.Run(fmt.Sprintf("linear/size=%d", size), func(b *testing.B) {
            for i := 0; i < b.N; i++ {
                Contains(slice, target)
            }
        })
        
        // Map lookup (excluding map creation)
        m := CreateMap(slice)
        b.Run(fmt.Sprintf("map/size=%d", size), func(b *testing.B) {
            for i := 0; i < b.N; i++ {
                ContainsMap(m, target)
            }
        })
        
        // Map with creation
        b.Run(fmt.Sprintf("map-with-create/size=%d", size), func(b *testing.B) {
            for i := 0; i < b.N; i++ {
                m := CreateMap(slice)
                ContainsMap(m, target)
            }
        })
    }
}
```
</details>

<details>
<summary>Click to reveal Exercise 6.6 Solution</summary>

```go
// Optimized version - compile regexes once
var (
    whitespaceRe  = regexp.MustCompile(`\s+`)
    punctuationRe = regexp.MustCompile(`[^\w\s]`)
)

func ProcessTextOptimized(texts []string) []string {
    // Pre-allocate result slice
    results := make([]string, 0, len(texts))
    
    for _, text := range texts {
        // Use pre-compiled regexes
        text = whitespaceRe.ReplaceAllString(text, " ")
        text = strings.ToLower(text)
        text = punctuationRe.ReplaceAllString(text, "")
        text = strings.TrimSpace(text)
        
        if text != "" {
            results = append(results, text)
        }
    }
    
    return results
}
```
</details>

