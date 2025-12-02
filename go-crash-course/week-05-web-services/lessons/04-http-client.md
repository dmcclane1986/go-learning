# Lesson 4: HTTP Client

## Learning Objectives
- Make HTTP requests properly
- Configure client timeouts
- Handle responses and errors
- Build reusable API clients

---

## 1. Basic Requests

```go
// Simple GET
resp, err := http.Get("https://api.example.com/users")
if err != nil {
    return err
}
defer resp.Body.Close()

body, _ := io.ReadAll(resp.Body)

// Simple POST
resp, err := http.Post(
    "https://api.example.com/users",
    "application/json",
    bytes.NewBuffer(jsonData),
)
```

## 2. Custom Client (Always Use!)

```go
// DON'T use default client in production
http.Get(url)  // No timeout!

// DO create configured client
client := &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}
```

## 3. Request with Context

```go
func fetchUser(ctx context.Context, id string) (*User, error) {
    url := fmt.Sprintf("https://api.example.com/users/%s", id)
    
    req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    if err != nil {
        return nil, err
    }
    
    req.Header.Set("Authorization", "Bearer "+token)
    req.Header.Set("Accept", "application/json")
    
    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
    }
    
    var user User
    if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
        return nil, err
    }
    
    return &user, nil
}
```

## 4. Reusable API Client

```go
type APIClient struct {
    baseURL    string
    httpClient *http.Client
    apiKey     string
}

func NewAPIClient(baseURL, apiKey string) *APIClient {
    return &APIClient{
        baseURL: baseURL,
        apiKey:  apiKey,
        httpClient: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

func (c *APIClient) do(ctx context.Context, method, path string, body any) (*http.Response, error) {
    url := c.baseURL + path
    
    var bodyReader io.Reader
    if body != nil {
        data, err := json.Marshal(body)
        if err != nil {
            return nil, err
        }
        bodyReader = bytes.NewReader(data)
    }
    
    req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
    if err != nil {
        return nil, err
    }
    
    req.Header.Set("Authorization", "Bearer "+c.apiKey)
    req.Header.Set("Content-Type", "application/json")
    
    return c.httpClient.Do(req)
}

func (c *APIClient) GetUser(ctx context.Context, id string) (*User, error) {
    resp, err := c.do(ctx, http.MethodGet, "/users/"+id, nil)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("status %d", resp.StatusCode)
    }
    
    var user User
    json.NewDecoder(resp.Body).Decode(&user)
    return &user, nil
}

func (c *APIClient) CreateUser(ctx context.Context, user *User) error {
    resp, err := c.do(ctx, http.MethodPost, "/users", user)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusCreated {
        return fmt.Errorf("status %d", resp.StatusCode)
    }
    
    return json.NewDecoder(resp.Body).Decode(user)
}
```

## 5. Error Handling

```go
type APIError struct {
    StatusCode int
    Message    string
    Body       []byte
}

func (e *APIError) Error() string {
    return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

func checkResponse(resp *http.Response) error {
    if resp.StatusCode >= 200 && resp.StatusCode < 300 {
        return nil
    }
    
    body, _ := io.ReadAll(resp.Body)
    
    return &APIError{
        StatusCode: resp.StatusCode,
        Message:    http.StatusText(resp.StatusCode),
        Body:       body,
    }
}
```

## 6. Retry Logic

```go
func (c *APIClient) doWithRetry(ctx context.Context, method, path string, body any) (*http.Response, error) {
    var lastErr error
    
    for attempt := 0; attempt < 3; attempt++ {
        if attempt > 0 {
            delay := time.Duration(attempt*attempt) * time.Second
            select {
            case <-time.After(delay):
            case <-ctx.Done():
                return nil, ctx.Err()
            }
        }
        
        resp, err := c.do(ctx, method, path, body)
        if err != nil {
            lastErr = err
            continue
        }
        
        // Don't retry client errors
        if resp.StatusCode >= 400 && resp.StatusCode < 500 {
            return resp, nil
        }
        
        // Retry server errors
        if resp.StatusCode >= 500 {
            resp.Body.Close()
            lastErr = fmt.Errorf("server error: %d", resp.StatusCode)
            continue
        }
        
        return resp, nil
    }
    
    return nil, lastErr
}
```

## Key Takeaways

1. **Always configure timeouts** - never use default client
2. **Use context** for cancellation
3. **Close response body** - use defer
4. **Check status codes** - don't assume success
5. **Build reusable clients** for APIs
6. **Implement retry** for resilience

