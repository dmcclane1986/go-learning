# Lesson 3: Configuration Management

## Learning Objectives
- Implement 12-factor app configuration
- Use environment variables effectively
- Layer configuration sources
- Handle secrets securely

---

## Configuration Philosophy

### The 12-Factor App Way

> Store config in the environment

Configuration should:
1. Be external to code
2. Change between environments
3. Never be committed to source control (secrets)

### Configuration Hierarchy (Priority Order)

1. Command-line flags (highest)
2. Environment variables
3. Config files
4. Default values (lowest)

---

## Basic Configuration Pattern

```go
package config

import (
    "os"
    "strconv"
    "time"
)

type Config struct {
    // Server
    Port         int
    Host         string
    ReadTimeout  time.Duration
    WriteTimeout time.Duration
    
    // Database
    DatabaseURL  string
    MaxDBConns   int
    
    // Features
    Debug        bool
    LogLevel     string
    
    // External Services
    RedisURL     string
    APIURL       string
    APIKey       string
}

func Load() *Config {
    return &Config{
        Port:         getEnvInt("PORT", 8080),
        Host:         getEnv("HOST", "0.0.0.0"),
        ReadTimeout:  getEnvDuration("READ_TIMEOUT", 15*time.Second),
        WriteTimeout: getEnvDuration("WRITE_TIMEOUT", 15*time.Second),
        
        DatabaseURL:  mustGetEnv("DATABASE_URL"),
        MaxDBConns:   getEnvInt("MAX_DB_CONNS", 25),
        
        Debug:        getEnvBool("DEBUG", false),
        LogLevel:     getEnv("LOG_LEVEL", "info"),
        
        RedisURL:     getEnv("REDIS_URL", ""),
        APIURL:       getEnv("API_URL", "https://api.example.com"),
        APIKey:       mustGetEnv("API_KEY"),
    }
}

// Helper functions
func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func mustGetEnv(key string) string {
    value := os.Getenv(key)
    if value == "" {
        panic(fmt.Sprintf("required environment variable %s is not set", key))
    }
    return value
}

func getEnvInt(key string, defaultValue int) int {
    if value := os.Getenv(key); value != "" {
        if i, err := strconv.Atoi(value); err == nil {
            return i
        }
    }
    return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
    if value := os.Getenv(key); value != "" {
        if b, err := strconv.ParseBool(value); err == nil {
            return b
        }
    }
    return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
    if value := os.Getenv(key); value != "" {
        if d, err := time.ParseDuration(value); err == nil {
            return d
        }
    }
    return defaultValue
}
```

---

## Using Command-Line Flags

```go
package config

import (
    "flag"
    "os"
    "time"
)

type Config struct {
    Port        int
    Host        string
    Debug       bool
    ConfigFile  string
    DatabaseURL string
}

func Load() *Config {
    cfg := &Config{}
    
    // Define flags with environment variable fallbacks
    flag.IntVar(&cfg.Port, "port", getEnvInt("PORT", 8080), "Server port")
    flag.StringVar(&cfg.Host, "host", getEnv("HOST", "0.0.0.0"), "Server host")
    flag.BoolVar(&cfg.Debug, "debug", getEnvBool("DEBUG", false), "Enable debug mode")
    flag.StringVar(&cfg.ConfigFile, "config", getEnv("CONFIG_FILE", ""), "Config file path")
    flag.StringVar(&cfg.DatabaseURL, "database-url", os.Getenv("DATABASE_URL"), "Database connection URL")
    
    flag.Parse()
    
    return cfg
}
```

---

## Configuration Files

### Using YAML/JSON Config

```go
package config

import (
    "os"
    
    "gopkg.in/yaml.v3"
)

type Config struct {
    Server   ServerConfig   `yaml:"server"`
    Database DatabaseConfig `yaml:"database"`
    Redis    RedisConfig    `yaml:"redis"`
    Features FeatureFlags   `yaml:"features"`
}

type ServerConfig struct {
    Port         int           `yaml:"port"`
    Host         string        `yaml:"host"`
    ReadTimeout  time.Duration `yaml:"read_timeout"`
    WriteTimeout time.Duration `yaml:"write_timeout"`
}

type DatabaseConfig struct {
    URL      string `yaml:"url"`
    MaxConns int    `yaml:"max_conns"`
}

type RedisConfig struct {
    URL string `yaml:"url"`
}

type FeatureFlags struct {
    NewUI    bool `yaml:"new_ui"`
    BetaAPI  bool `yaml:"beta_api"`
}

func LoadFromFile(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("reading config file: %w", err)
    }
    
    // Expand environment variables in config
    data = []byte(os.ExpandEnv(string(data)))
    
    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, fmt.Errorf("parsing config: %w", err)
    }
    
    return &cfg, nil
}
```

### Config File with Env Expansion

```yaml
# config.yaml
server:
  port: ${PORT:8080}
  host: ${HOST:0.0.0.0}
  read_timeout: 15s
  write_timeout: 15s

database:
  url: ${DATABASE_URL}
  max_conns: ${MAX_DB_CONNS:25}

redis:
  url: ${REDIS_URL:redis://localhost:6379}

features:
  new_ui: ${FEATURE_NEW_UI:false}
  beta_api: false
```

---

## Layered Configuration

Combine multiple sources:

```go
package config

import (
    "flag"
    "os"
    
    "gopkg.in/yaml.v3"
)

func Load() (*Config, error) {
    // 1. Start with defaults
    cfg := &Config{
        Server: ServerConfig{
            Port: 8080,
            Host: "0.0.0.0",
        },
        Database: DatabaseConfig{
            MaxConns: 25,
        },
    }
    
    // 2. Load config file if specified
    configPath := flag.String("config", os.Getenv("CONFIG_FILE"), "Config file path")
    flag.Parse()
    
    if *configPath != "" {
        if err := loadFile(cfg, *configPath); err != nil {
            return nil, err
        }
    }
    
    // 3. Override with environment variables
    loadEnv(cfg)
    
    // 4. Validate
    if err := cfg.Validate(); err != nil {
        return nil, err
    }
    
    return cfg, nil
}

func loadFile(cfg *Config, path string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return err
    }
    return yaml.Unmarshal(data, cfg)
}

func loadEnv(cfg *Config) {
    if port := os.Getenv("PORT"); port != "" {
        cfg.Server.Port, _ = strconv.Atoi(port)
    }
    if url := os.Getenv("DATABASE_URL"); url != "" {
        cfg.Database.URL = url
    }
    // ... more overrides
}

func (c *Config) Validate() error {
    if c.Database.URL == "" {
        return errors.New("DATABASE_URL is required")
    }
    if c.Server.Port < 1 || c.Server.Port > 65535 {
        return errors.New("invalid port number")
    }
    return nil
}
```

---

## Secrets Management

### Never Hardcode Secrets!

```go
// BAD - Never do this!
const APIKey = "sk_live_abc123"

// GOOD - From environment
apiKey := os.Getenv("API_KEY")
```

### Secret Sources

1. **Environment Variables**: Simple, widely supported
2. **Secret Files**: Docker secrets, Kubernetes secrets
3. **Secret Managers**: HashiCorp Vault, AWS Secrets Manager

### Reading Secret Files

```go
func loadSecret(path string) (string, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return "", err
    }
    return strings.TrimSpace(string(data)), nil
}

func LoadSecrets() (*Secrets, error) {
    secrets := &Secrets{}
    
    // Try environment first, then secret file
    if apiKey := os.Getenv("API_KEY"); apiKey != "" {
        secrets.APIKey = apiKey
    } else if path := os.Getenv("API_KEY_FILE"); path != "" {
        key, err := loadSecret(path)
        if err != nil {
            return nil, fmt.Errorf("loading API key: %w", err)
        }
        secrets.APIKey = key
    }
    
    return secrets, nil
}
```

---

## Configuration Validation

```go
type Config struct {
    Port        int    `validate:"required,min=1,max=65535"`
    DatabaseURL string `validate:"required,url"`
    LogLevel    string `validate:"oneof=debug info warn error"`
}

func (c *Config) Validate() error {
    var errs []error
    
    if c.Port < 1 || c.Port > 65535 {
        errs = append(errs, fmt.Errorf("port must be between 1 and 65535"))
    }
    
    if c.DatabaseURL == "" {
        errs = append(errs, fmt.Errorf("database URL is required"))
    }
    
    validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
    if !validLevels[c.LogLevel] {
        errs = append(errs, fmt.Errorf("invalid log level: %s", c.LogLevel))
    }
    
    if len(errs) > 0 {
        return errors.Join(errs...)
    }
    
    return nil
}
```

---

## Hot Reloading (Advanced)

```go
type ConfigManager struct {
    mu       sync.RWMutex
    config   *Config
    watchers []func(*Config)
}

func NewConfigManager(initialConfig *Config) *ConfigManager {
    return &ConfigManager{
        config: initialConfig,
    }
}

func (m *ConfigManager) Get() *Config {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.config
}

func (m *ConfigManager) Update(newConfig *Config) {
    m.mu.Lock()
    m.config = newConfig
    watchers := m.watchers
    m.mu.Unlock()
    
    // Notify watchers
    for _, fn := range watchers {
        fn(newConfig)
    }
}

func (m *ConfigManager) OnChange(fn func(*Config)) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.watchers = append(m.watchers, fn)
}

// Usage
configManager.OnChange(func(cfg *Config) {
    log.Info("Configuration updated", "debug", cfg.Debug)
})
```

---

## Exercises

### Exercise 3.1: Complete Config Package

Create a config package that:
1. Loads from environment, file, and flags
2. Supports different environments (dev, staging, prod)
3. Validates all required fields
4. Provides sensible defaults

### Exercise 3.2: Secret Manager Integration

Implement a secrets loader that:
1. Reads from environment variables
2. Falls back to files
3. Can integrate with a mock vault

### Exercise 3.3: Feature Flags

Implement a feature flag system that:
1. Loads flags from config
2. Supports enabling per-user
3. Can be updated at runtime

---

## Key Takeaways

1. **External config**: Never hardcode configuration
2. **Layer sources**: Defaults → File → Env → Flags
3. **Validate early**: Fail fast on invalid config
4. **Separate secrets**: Never commit secrets to source
5. **Type safety**: Use typed config structs

---

## Next Lesson
[Docker & Deployment →](./04-docker-deployment.md)

