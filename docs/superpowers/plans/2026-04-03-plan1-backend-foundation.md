# Plan 1: Backend Foundation — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a functional Go API server with User authentication (register/login/JWT) and Environment Variable management (encrypted CRUD), following DDD + Clean Architecture.

**Architecture:** Vertical-sliced DDD with four layers (Domain → Application → Interface → Infrastructure). Each bounded context (`user`, `envvar`) is self-contained. Shared infrastructure lives in `internal/pkg/`. Module assembly uses `fx`.

**Tech Stack:** Go, chi (HTTP router), xorm (ORM), fx (DI), slog (logging), oops (errors), mediator (events), bcrypt (password), AES-GCM (encryption), JWT (auth), MySQL

---

## File Structure

```
fireman/
├── cmd/
│   └── server/
│       └── main.go                          # Entry point, fx wiring
├── configs/
│   └── default.yml                          # App configuration
├── internal/
│   ├── user/                                # User bounded context
│   │   ├── domain/
│   │   │   ├── user.go                      # User aggregate root
│   │   │   ├── valueobject.go               # Email, HashedPassword, UserStatus
│   │   │   ├── event.go                     # Domain events
│   │   │   ├── repository.go                # Write repository interface
│   │   │   └── error.go                     # Domain errors
│   │   ├── application/
│   │   │   ├── application.go               # Application service struct + constructor
│   │   │   ├── command.go                   # RegisterUser, Login commands
│   │   │   ├── handler.go                   # Command handlers
│   │   │   ├── query.go                     # Query definitions
│   │   │   ├── query_repository.go          # Read repository interface
│   │   │   ├── dto.go                       # UserDetailDTO, UserTokenDTO
│   │   │   └── token_service.go             # TokenService interface
│   │   ├── interfaces/
│   │   │   └── http/
│   │   │       └── handler.go               # REST handlers (register, login)
│   │   ├── infrastructure/
│   │   │   ├── persistence/
│   │   │   │   ├── do.go                    # UserDO (xorm model)
│   │   │   │   ├── repository.go            # Write repository impl
│   │   │   │   ├── query_repository.go      # Read repository impl
│   │   │   │   └── converter.go             # DO <-> Entity conversion
│   │   │   └── auth/
│   │   │       └── jwt.go                   # JWT TokenService impl
│   │   └── user.go                          # fx Module
│   ├── envvar/                              # EnvVariable bounded context
│   │   ├── domain/
│   │   │   ├── envvar.go                    # EnvVariable aggregate root
│   │   │   ├── valueobject.go               # Scope value object
│   │   │   ├── repository.go                # Write repository interface
│   │   │   └── error.go                     # Domain errors
│   │   ├── application/
│   │   │   ├── application.go               # Application service struct
│   │   │   ├── command.go                   # Create, Update, Delete commands
│   │   │   ├── handler.go                   # Command handlers
│   │   │   ├── query.go                     # Query definitions
│   │   │   ├── query_repository.go          # Read repository interface
│   │   │   ├── dto.go                       # EnvVarDTO
│   │   │   └── encryptor.go                 # Encryptor interface
│   │   ├── interfaces/
│   │   │   └── http/
│   │   │       └── handler.go               # REST handlers (CRUD)
│   │   ├── infrastructure/
│   │   │   ├── persistence/
│   │   │   │   ├── do.go                    # EnvVariableDO
│   │   │   │   ├── repository.go            # Write repository impl
│   │   │   │   ├── query_repository.go      # Read repository impl
│   │   │   │   └── converter.go             # DO <-> Entity conversion
│   │   │   └── crypto/
│   │   │       └── aes.go                   # AES-GCM Encryptor impl
│   │   └── envvar.go                        # fx Module
│   └── pkg/                                 # Shared infrastructure
│       ├── config/
│       │   └── config.go                    # Config struct + loader
│       ├── database/
│       │   ├── database.go                  # xorm engine setup + fx provider
│       │   └── timestamp.go                 # Timestamp type (bigint ms)
│       └── httpsrv/
│           ├── server.go                    # Chi server + fx lifecycle
│           ├── response.go                  # Unified response envelope
│           ├── middleware.go                # Logging, recovery, request-id
│           └── auth.go                      # JWT auth middleware
├── scripts/
│   └── sql/
│       ├── 001_create_user.sql
│       └── 002_create_env_variable.sql
├── go.mod
└── go.sum
```

---

### Task 1: Project Scaffolding + Config

**Files:**
- Create: `go.mod`
- Create: `configs/default.yml`
- Create: `internal/pkg/config/config.go`

- [ ] **Step 1: Initialize Go module**

```bash
cd /home/xuhao/fireman
go mod init github.com/jacexh/fireman
```

- [ ] **Step 2: Create config file**

Create `configs/default.yml`:

```yaml
server:
  addr: ":8080"

database:
  dsn: "root:root@tcp(127.0.0.1:3306)/fireman?charset=utf8mb4&parseTime=true&loc=Local"
  max_open_conns: 20
  max_idle_conns: 10

auth:
  jwt_secret: "fireman-dev-secret-change-in-production"
  token_expiry: "24h"

encryption:
  key: "a]very$ecretKey!32bytesLong!!!!!"  # Must be exactly 32 bytes for AES-256
```

- [ ] **Step 3: Write config loader**

Create `internal/pkg/config/config.go`:

```go
package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Database   DatabaseConfig   `yaml:"database"`
	Auth       AuthConfig       `yaml:"auth"`
	Encryption EncryptionConfig `yaml:"encryption"`
}

type ServerConfig struct {
	Addr string `yaml:"addr"`
}

type DatabaseConfig struct {
	DSN          string `yaml:"dsn"`
	MaxOpenConns int    `yaml:"max_open_conns"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
}

type AuthConfig struct {
	JWTSecret   string        `yaml:"jwt_secret"`
	TokenExpiry time.Duration `yaml:"token_expiry"`
}

type EncryptionConfig struct {
	Key string `yaml:"key"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
```

- [ ] **Step 4: Install dependencies and verify**

```bash
cd /home/xuhao/fireman
go get gopkg.in/yaml.v3
go build ./internal/pkg/config/
```

Expected: build succeeds with no errors.

- [ ] **Step 5: Commit**

```bash
git add cmd/ configs/ internal/pkg/config/ go.mod go.sum
git commit -m "feat: project scaffolding with config loader"
```

---

### Task 2: Shared Infrastructure — Database

**Files:**
- Create: `internal/pkg/database/timestamp.go`
- Create: `internal/pkg/database/database.go`

- [ ] **Step 1: Write Timestamp type tests**

Create `internal/pkg/database/timestamp_test.go`:

```go
package database

import (
	"testing"
	"time"
)

func TestTimestamp_ToTime(t *testing.T) {
	now := time.Now()
	ts := NewTimestamp(now)
	got := ts.ToTime()
	if got.UnixMilli() != now.UnixMilli() {
		t.Errorf("ToTime() = %v, want %v", got.UnixMilli(), now.UnixMilli())
	}
}

func TestTimestamp_Zero(t *testing.T) {
	var ts Timestamp
	if ts != 0 {
		t.Error("zero Timestamp should be 0")
	}
	if !ts.ToTime().IsZero() {
		t.Error("zero Timestamp.ToTime() should be zero time")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /home/xuhao/fireman
go test ./internal/pkg/database/ -v
```

Expected: FAIL — `NewTimestamp` and `Timestamp` not defined.

- [ ] **Step 3: Implement Timestamp type**

Create `internal/pkg/database/timestamp.go`:

```go
package database

import "time"

// Timestamp stores Unix timestamp in milliseconds as bigint.
type Timestamp int64

func NewTimestamp(t time.Time) Timestamp {
	if t.IsZero() {
		return 0
	}
	return Timestamp(t.UnixMilli())
}

func (t Timestamp) ToTime() time.Time {
	if t == 0 {
		return time.Time{}
	}
	return time.UnixMilli(int64(t))
}
```

- [ ] **Step 4: Run test to verify it passes**

```bash
go test ./internal/pkg/database/ -v
```

Expected: PASS.

- [ ] **Step 5: Write database engine setup**

Create `internal/pkg/database/database.go`:

```go
package database

import (
	"context"
	"log/slog"

	"go.uber.org/fx"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/pkg/config"

	_ "github.com/go-sql-driver/mysql"
)

func NewEngine(lc fx.Lifecycle, cfg *config.Config) (*xorm.Engine, error) {
	engine, err := xorm.NewEngine("mysql", cfg.Database.DSN)
	if err != nil {
		return nil, err
	}
	engine.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	engine.SetMaxIdleConns(cfg.Database.MaxIdleConns)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			slog.Info("database connection established")
			return engine.PingContext(ctx)
		},
		OnStop: func(ctx context.Context) error {
			slog.Info("closing database connection")
			return engine.Close()
		},
	})

	return engine, nil
}
```

- [ ] **Step 6: Install dependencies and verify build**

```bash
cd /home/xuhao/fireman
go get go.uber.org/fx
go get xorm.io/xorm
go get github.com/go-sql-driver/mysql
go build ./internal/pkg/database/
```

Expected: build succeeds.

- [ ] **Step 7: Commit**

```bash
git add internal/pkg/database/ go.mod go.sum
git commit -m "feat: database engine setup with Timestamp type"
```

---

### Task 3: Shared Infrastructure — HTTP Server + Response Helpers

**Files:**
- Create: `internal/pkg/httpsrv/response.go`
- Create: `internal/pkg/httpsrv/middleware.go`
- Create: `internal/pkg/httpsrv/server.go`
- Create: `internal/pkg/httpsrv/auth.go`

- [ ] **Step 1: Write response envelope**

Create `internal/pkg/httpsrv/response.go`:

```go
package httpsrv

import (
	"encoding/json"
	"net/http"
)

// Envelope is the unified response envelope per REST API standard.
type Envelope struct {
	Data       any         `json:"data,omitempty"`
	Error      *ErrorBody  `json:"error,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
	Meta       *Meta       `json:"meta,omitempty"`
}

type ErrorBody struct {
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Details []FieldError  `json:"details,omitempty"`
}

type FieldError struct {
	Field string `json:"field"`
	Issue string `json:"issue"`
}

type Pagination struct {
	Cursor  string `json:"cursor,omitempty"`
	HasMore bool   `json:"hasMore"`
}

type Meta struct {
	RequestID string `json:"requestId,omitempty"`
}

func JSON(w http.ResponseWriter, r *http.Request, status int, data any) {
	env := Envelope{
		Data: data,
		Meta: &Meta{RequestID: GetRequestID(r.Context())},
	}
	writeJSON(w, status, env)
}

func JSONList(w http.ResponseWriter, r *http.Request, data any, pagination *Pagination) {
	env := Envelope{
		Data:       data,
		Pagination: pagination,
		Meta:       &Meta{RequestID: GetRequestID(r.Context())},
	}
	writeJSON(w, http.StatusOK, env)
}

func JSONError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	env := Envelope{
		Error: &ErrorBody{Code: code, Message: message},
		Meta:  &Meta{RequestID: GetRequestID(r.Context())},
	}
	writeJSON(w, status, env)
}

func JSONValidationError(w http.ResponseWriter, r *http.Request, details []FieldError) {
	env := Envelope{
		Error: &ErrorBody{
			Code:    "VALIDATION_FAILED",
			Message: "One or more fields failed validation",
			Details: details,
		},
		Meta: &Meta{RequestID: GetRequestID(r.Context())},
	}
	writeJSON(w, http.StatusUnprocessableEntity, env)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
```

- [ ] **Step 2: Write middleware (request ID, logging, recovery)**

Create `internal/pkg/httpsrv/middleware.go`:

```go
package httpsrv

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type contextKey string

const requestIDKey contextKey = "requestID"

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if id == "" {
			id = uuid.Must(uuid.NewV7()).String()
		}
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		w.Header().Set("X-Request-Id", id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(ww, r)
		slog.Info("http request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", ww.status),
			slog.Duration("latency", time.Since(start)),
			slog.String("request_id", GetRequestID(r.Context())),
		)
	})
}

func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				slog.Error("panic recovered", slog.Any("error", err))
				JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
```

- [ ] **Step 3: Write JWT auth middleware**

Create `internal/pkg/httpsrv/auth.go`:

```go
package httpsrv

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/jacexh/fireman/internal/pkg/config"
)

const userIDKey contextKey = "userID"

func GetUserID(ctx context.Context) string {
	if id, ok := ctx.Value(userIDKey).(string); ok {
		return id
	}
	return ""
}

func AuthRequired(cfg *config.AuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				JSONError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid authorization header")
				return
			}

			tokenStr := strings.TrimPrefix(header, "Bearer ")
			token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
				return []byte(cfg.JWTSecret), nil
			})
			if err != nil || !token.Valid {
				JSONError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token")
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				JSONError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token claims")
				return
			}

			userID, ok := claims["sub"].(string)
			if !ok || userID == "" {
				JSONError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid token subject")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
```

- [ ] **Step 4: Write HTTP server with fx lifecycle**

Create `internal/pkg/httpsrv/server.go`:

```go
package httpsrv

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/pkg/config"
)

type Server struct {
	Router chi.Router
	cfg    *config.Config
}

func NewServer(lc fx.Lifecycle, cfg *config.Config) *Server {
	r := chi.NewRouter()
	r.Use(Recovery)
	r.Use(RequestID)
	r.Use(SecurityHeaders)
	r.Use(Logger)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		JSON(w, r, http.StatusOK, map[string]string{"status": "healthy"})
	})

	srv := &Server{Router: r, cfg: cfg}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				slog.Info("http server starting", slog.String("addr", cfg.Server.Addr))
				if err := http.ListenAndServe(cfg.Server.Addr, r); err != nil && err != http.ErrServerClosed {
					slog.Error("http server error", slog.Any("error", err))
				}
			}()
			return nil
		},
	})

	return srv
}
```

- [ ] **Step 5: Install dependencies and verify build**

```bash
cd /home/xuhao/fireman
go get github.com/go-chi/chi/v5
go get github.com/golang-jwt/jwt/v5
go get github.com/google/uuid
go build ./internal/pkg/httpsrv/
```

Expected: build succeeds.

- [ ] **Step 6: Commit**

```bash
git add internal/pkg/httpsrv/ go.mod go.sum
git commit -m "feat: HTTP server with response envelope, auth middleware, and security headers"
```

---

### Task 4: Database Migrations

**Files:**
- Create: `scripts/sql/001_create_user.sql`
- Create: `scripts/sql/002_create_env_variable.sql`

- [ ] **Step 1: Write user table migration**

Create `scripts/sql/001_create_user.sql`:

```sql
-- UP
CREATE TABLE `user` (
  `id` varchar(36) NOT NULL COMMENT 'Primary key ID, UUID format',
  `username` varchar(64) NOT NULL DEFAULT '' COMMENT 'Username',
  `email` varchar(255) NOT NULL DEFAULT '' COMMENT 'Email address',
  `password_hash` varchar(255) NOT NULL DEFAULT '' COMMENT 'Bcrypt hashed password',
  `version` int unsigned NOT NULL DEFAULT '0' COMMENT 'Optimistic lock version',
  `created_at` bigint NOT NULL DEFAULT '0' COMMENT 'Creation timestamp (milliseconds)',
  `updated_at` bigint NOT NULL DEFAULT '0' COMMENT 'Update timestamp (milliseconds)',
  `deleted_at` bigint NOT NULL DEFAULT '0' COMMENT 'Soft delete timestamp (milliseconds), 0 means not deleted',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_email` (`email`),
  UNIQUE KEY `uniq_username` (`username`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='User table';

-- DOWN
DROP TABLE IF EXISTS `user`;
```

- [ ] **Step 2: Write env_variable table migration**

Create `scripts/sql/002_create_env_variable.sql`:

```sql
-- UP
CREATE TABLE `env_variable` (
  `id` varchar(36) NOT NULL COMMENT 'Primary key ID, UUID format',
  `user_id` varchar(36) NOT NULL DEFAULT '' COMMENT 'Owner user ID',
  `key_name` varchar(128) NOT NULL DEFAULT '' COMMENT 'Variable key name',
  `encrypted_value` varchar(2048) NOT NULL DEFAULT '' COMMENT 'AES-GCM encrypted variable value',
  `scope` tinyint unsigned NOT NULL DEFAULT '0' COMMENT 'Scope: 0-global, 1-per-task',
  `version` int unsigned NOT NULL DEFAULT '0' COMMENT 'Optimistic lock version',
  `created_at` bigint NOT NULL DEFAULT '0' COMMENT 'Creation timestamp (milliseconds)',
  `updated_at` bigint NOT NULL DEFAULT '0' COMMENT 'Update timestamp (milliseconds)',
  `deleted_at` bigint NOT NULL DEFAULT '0' COMMENT 'Soft delete timestamp (milliseconds), 0 means not deleted',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_user_id_key_name` (`user_id`, `key_name`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Environment variable table';

-- DOWN
DROP TABLE IF EXISTS `env_variable`;
```

- [ ] **Step 3: Commit**

```bash
git add scripts/sql/
git commit -m "feat: database migrations for user and env_variable tables"
```

---

### Task 5: User Bounded Context — Domain Layer

**Files:**
- Create: `internal/user/domain/error.go`
- Create: `internal/user/domain/valueobject.go`
- Create: `internal/user/domain/event.go`
- Create: `internal/user/domain/repository.go`
- Create: `internal/user/domain/user.go`
- Test: `internal/user/domain/user_test.go`

- [ ] **Step 1: Write domain errors**

Create `internal/user/domain/error.go`:

```go
package domain

import "errors"

var (
	ErrInvalidEmail           = errors.New("invalid email format")
	ErrWeakPassword           = errors.New("password must be at least 8 characters")
	ErrEmptyUsername           = errors.New("username must not be empty")
	ErrIncorrectPassword      = errors.New("incorrect password")
	ErrConcurrentModification = errors.New("concurrent modification detected")
)
```

- [ ] **Step 2: Write value objects**

Create `internal/user/domain/valueobject.go`:

```go
package domain

import (
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// Email value object
type Email string

func NewEmail(raw string) (Email, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || !strings.Contains(raw, "@") || !strings.Contains(raw, ".") {
		return "", ErrInvalidEmail
	}
	return Email(strings.ToLower(raw)), nil
}

func (e Email) String() string { return string(e) }

// HashedPassword value object
type HashedPassword []byte

func NewHashedPassword(raw string) (HashedPassword, error) {
	if len(raw) < 8 {
		return nil, ErrWeakPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return HashedPassword(hash), nil
}

func RestoreHashedPassword(hash []byte) HashedPassword {
	return HashedPassword(hash)
}

func (p HashedPassword) Verify(raw string) bool {
	return bcrypt.CompareHashAndPassword(p, []byte(raw)) == nil
}
```

- [ ] **Step 3: Write domain events**

Create `internal/user/domain/event.go`:

```go
package domain

import "github.com/go-jimu/components/mediator"

const (
	EventKindUserRegistered mediator.EventKind = "user.registered"
)

type EventUserRegistered struct {
	ID       string
	Username string
	Email    string
}

func (e EventUserRegistered) Kind() mediator.EventKind { return EventKindUserRegistered }
```

- [ ] **Step 4: Write repository interface**

Create `internal/user/domain/repository.go`:

```go
package domain

import "context"

type Repository interface {
	Get(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email Email) (*User, error)
	Save(ctx context.Context, user *User) error
}
```

- [ ] **Step 5: Write failing tests for User aggregate**

Create `internal/user/domain/user_test.go`:

```go
package domain

import (
	"testing"
)

func TestNewUser_Success(t *testing.T) {
	user, err := NewUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("NewUser() error = %v", err)
	}
	if user.ID == "" {
		t.Error("expected non-empty ID")
	}
	if user.Username != "testuser" {
		t.Errorf("Username = %q, want %q", user.Username, "testuser")
	}
	if user.Email.String() != "test@example.com" {
		t.Errorf("Email = %q, want %q", user.Email, "test@example.com")
	}
	if user.Version != 0 {
		t.Errorf("Version = %d, want 0", user.Version)
	}
	if user.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
}

func TestNewUser_InvalidEmail(t *testing.T) {
	_, err := NewUser("testuser", "invalid-email", "password123")
	if err != ErrInvalidEmail {
		t.Errorf("expected ErrInvalidEmail, got %v", err)
	}
}

func TestNewUser_WeakPassword(t *testing.T) {
	_, err := NewUser("testuser", "test@example.com", "short")
	if err != ErrWeakPassword {
		t.Errorf("expected ErrWeakPassword, got %v", err)
	}
}

func TestNewUser_EmptyUsername(t *testing.T) {
	_, err := NewUser("", "test@example.com", "password123")
	if err != ErrEmptyUsername {
		t.Errorf("expected ErrEmptyUsername, got %v", err)
	}
}

func TestUser_VerifyPassword(t *testing.T) {
	user, err := NewUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("NewUser() error = %v", err)
	}
	if !user.PasswordHash.Verify("password123") {
		t.Error("VerifyPassword should return true for correct password")
	}
	if user.PasswordHash.Verify("wrongpassword") {
		t.Error("VerifyPassword should return false for wrong password")
	}
}

func TestNewUser_HasEventCollection(t *testing.T) {
	user, err := NewUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("NewUser() error = %v", err)
	}
	// Events are collected internally; verified via integration test with mediator
	if user.Events == nil {
		t.Error("expected non-nil Events collection")
	}
}
```

- [ ] **Step 6: Run tests to verify they fail**

```bash
cd /home/xuhao/fireman
go get golang.org/x/crypto
go get github.com/go-jimu/components/mediator
go test ./internal/user/domain/ -v
```

Expected: FAIL — `NewUser` not defined.

- [ ] **Step 7: Implement User aggregate root**

Create `internal/user/domain/user.go`:

```go
package domain

import (
	"strings"
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/google/uuid"
)

type User struct {
	ID           string
	Username     string
	Email        Email
	PasswordHash HashedPassword
	Events       mediator.EventCollection
	Version      int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewUser(username, rawEmail, rawPassword string) (*User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, ErrEmptyUsername
	}

	email, err := NewEmail(rawEmail)
	if err != nil {
		return nil, err
	}

	hash, err := NewHashedPassword(rawPassword)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	user := &User{
		ID:           uuid.Must(uuid.NewV7()).String(),
		Username:     username,
		Email:        email,
		PasswordHash: hash,
		Events:       mediator.NewEventCollection(),
		Version:      0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	user.Events.Add(EventUserRegistered{
		ID:       user.ID,
		Username: username,
		Email:    email.String(),
	})

	return user, nil
}
```

- [ ] **Step 8: Run tests to verify they pass**

```bash
go test ./internal/user/domain/ -v
```

Expected: all tests PASS.

- [ ] **Step 9: Commit**

```bash
git add internal/user/domain/ go.mod go.sum
git commit -m "feat: user domain layer with aggregate, value objects, events"
```

---

### Task 6: User Bounded Context — Infrastructure Layer

**Files:**
- Create: `internal/user/infrastructure/persistence/do.go`
- Create: `internal/user/infrastructure/persistence/converter.go`
- Create: `internal/user/infrastructure/persistence/repository.go`
- Create: `internal/user/infrastructure/persistence/query_repository.go`
- Create: `internal/user/infrastructure/auth/jwt.go`
- Create: `internal/user/application/token_service.go`

- [ ] **Step 1: Write UserDO (data object)**

Create `internal/user/infrastructure/persistence/do.go`:

```go
package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type UserDO struct {
	ID           string             `xorm:"'id' pk"`
	Username     string             `xorm:"'username'"`
	Email        string             `xorm:"'email'"`
	PasswordHash []byte             `xorm:"'password_hash'"`
	Version      int                `xorm:"'version'"`
	CreatedAt    database.Timestamp `xorm:"'created_at'"`
	UpdatedAt    database.Timestamp `xorm:"'updated_at'"`
	DeletedAt    database.Timestamp `xorm:"'deleted_at' deleted"`
}

func (UserDO) TableName() string {
	return "user"
}
```

- [ ] **Step 2: Write DO <-> Entity converter**

Create `internal/user/infrastructure/persistence/converter.go`:

```go
package persistence

import (
	"github.com/go-jimu/components/mediator"

	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/user/domain"
)

func toEntity(do *UserDO) *domain.User {
	return &domain.User{
		ID:           do.ID,
		Username:     do.Username,
		Email:        domain.Email(do.Email),
		PasswordHash: domain.RestoreHashedPassword(do.PasswordHash),
		Events:       mediator.NewEventCollection(),
		Version:      do.Version,
		CreatedAt:    do.CreatedAt.ToTime(),
		UpdatedAt:    do.UpdatedAt.ToTime(),
	}
}

func toDO(user *domain.User) *UserDO {
	return &UserDO{
		ID:           user.ID,
		Username:     user.Username,
		Email:        user.Email.String(),
		PasswordHash: user.PasswordHash,
		Version:      user.Version,
		CreatedAt:    database.NewTimestamp(user.CreatedAt),
		UpdatedAt:    database.NewTimestamp(user.UpdatedAt),
	}
}
```

- [ ] **Step 3: Write repository implementation**

Create `internal/user/infrastructure/persistence/repository.go`:

```go
package persistence

import (
	"context"
	"database/sql"
	"errors"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/user/domain"
)

var _ domain.Repository = (*userRepository)(nil)

type userRepository struct {
	db *xorm.Engine
}

func NewRepository(db *xorm.Engine) domain.Repository {
	return &userRepository{db: db}
}

func (r *userRepository) Get(ctx context.Context, id string) (*domain.User, error) {
	var do UserDO
	has, err := r.db.Context(ctx).ID(id).Where("deleted_at = 0").Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, oops.With("id", id).Wrap(sql.ErrNoRows)
	}
	return toEntity(&do), nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	var do UserDO
	has, err := r.db.Context(ctx).Where("email = ? AND deleted_at = 0", email.String()).Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, oops.With("email", email).Wrap(sql.ErrNoRows)
	}
	return toEntity(&do), nil
}

func (r *userRepository) Save(ctx context.Context, user *domain.User) error {
	do := toDO(user)

	if user.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		if err != nil {
			return oops.Wrap(err)
		}
		return nil
	}

	do.Version = user.Version + 1
	affected, err := r.db.Context(ctx).
		Where("version = ? AND deleted_at = 0", user.Version).
		ID(user.ID).
		Cols("username", "email", "password_hash", "version", "updated_at").
		Update(do)
	if err != nil {
		return oops.Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}
```

- [ ] **Step 4: Write TokenService interface in application layer**

Create `internal/user/application/token_service.go`:

```go
package application

type TokenService interface {
	Generate(userID string) (string, error)
}
```

- [ ] **Step 5: Write query repository interface**

Create `internal/user/application/query_repository.go`:

```go
package application

import "context"

type QueryRepository interface {
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
}
```

- [ ] **Step 6: Write query repository implementation**

Create `internal/user/infrastructure/persistence/query_repository.go`:

```go
package persistence

import (
	"context"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/user/application"
)

var _ application.QueryRepository = (*userQueryRepository)(nil)

type userQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &userQueryRepository{db: db}
}

func (r *userQueryRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	has, err := r.db.Context(ctx).Table("user").
		Where("email = ? AND deleted_at = 0", email).
		Exist()
	if err != nil {
		return false, oops.Wrap(err)
	}
	return has, nil
}

func (r *userQueryRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	has, err := r.db.Context(ctx).Table("user").
		Where("username = ? AND deleted_at = 0", username).
		Exist()
	if err != nil {
		return false, oops.Wrap(err)
	}
	return has, nil
}
```

- [ ] **Step 7: Write JWT TokenService implementation**

Create `internal/user/infrastructure/auth/jwt.go`:

```go
package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/user/application"
)

var _ application.TokenService = (*jwtTokenService)(nil)

type jwtTokenService struct {
	secret []byte
	expiry time.Duration
}

func NewTokenService(cfg *config.Config) application.TokenService {
	return &jwtTokenService{
		secret: []byte(cfg.Auth.JWTSecret),
		expiry: cfg.Auth.TokenExpiry,
	}
}

func (s *jwtTokenService) Generate(userID string) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.expiry)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}
```

- [ ] **Step 8: Install dependencies and verify build**

```bash
cd /home/xuhao/fireman
go get github.com/samber/oops
go build ./internal/user/...
```

Expected: build succeeds.

- [ ] **Step 9: Commit**

```bash
git add internal/user/infrastructure/ internal/user/application/token_service.go internal/user/application/query_repository.go go.mod go.sum
git commit -m "feat: user infrastructure layer with persistence, JWT, and query repository"
```

---

### Task 7: User Bounded Context — Application Layer

**Files:**
- Create: `internal/user/application/dto.go`
- Create: `internal/user/application/command.go`
- Create: `internal/user/application/query.go`
- Create: `internal/user/application/handler.go`
- Create: `internal/user/application/application.go`

- [ ] **Step 1: Write DTOs**

Create `internal/user/application/dto.go`:

```go
package application

type UserTokenDTO struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Token    string `json:"token"`
}
```

- [ ] **Step 2: Write command definitions**

Create `internal/user/application/command.go`:

```go
package application

type CommandRegisterUser struct {
	Username string
	Email    string
	Password string
}

type CommandLogin struct {
	Email    string
	Password string
}
```

- [ ] **Step 3: Write handler tests**

Create `internal/user/application/handler_test.go`:

```go
package application

import (
	"context"
	"testing"

	"github.com/jacexh/fireman/internal/user/domain"
)

// --- mock repository ---

type mockRepository struct {
	users map[string]*domain.User
}

func newMockRepository() *mockRepository {
	return &mockRepository{users: make(map[string]*domain.User)}
}

func (m *mockRepository) Get(ctx context.Context, id string) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, domain.ErrConcurrentModification // simulate not found
	}
	return u, nil
}

func (m *mockRepository) GetByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, domain.ErrIncorrectPassword
}

func (m *mockRepository) Save(ctx context.Context, user *domain.User) error {
	m.users[user.ID] = user
	return nil
}

// --- mock query repository ---

type mockQueryRepository struct {
	emails    map[string]bool
	usernames map[string]bool
}

func newMockQueryRepository() *mockQueryRepository {
	return &mockQueryRepository{
		emails:    make(map[string]bool),
		usernames: make(map[string]bool),
	}
}

func (m *mockQueryRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	return m.emails[email], nil
}

func (m *mockQueryRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	return m.usernames[username], nil
}

// --- mock token service ---

type mockTokenService struct{}

func (m *mockTokenService) Generate(userID string) (string, error) {
	return "mock-jwt-token-" + userID, nil
}

// --- tests ---

func TestRegisterUser_Success(t *testing.T) {
	repo := newMockRepository()
	qr := newMockQueryRepository()
	ts := &mockTokenService{}
	h := NewCommandRegisterUserHandler(repo, qr, ts)

	dto, err := h.Handle(context.Background(), &CommandRegisterUser{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if dto.Username != "testuser" {
		t.Errorf("Username = %q, want %q", dto.Username, "testuser")
	}
	if dto.Token == "" {
		t.Error("expected non-empty token")
	}
}

func TestRegisterUser_DuplicateEmail(t *testing.T) {
	repo := newMockRepository()
	qr := newMockQueryRepository()
	qr.emails["test@example.com"] = true
	ts := &mockTokenService{}
	h := NewCommandRegisterUserHandler(repo, qr, ts)

	_, err := h.Handle(context.Background(), &CommandRegisterUser{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	})
	if err == nil {
		t.Error("expected error for duplicate email")
	}
}
```

- [ ] **Step 4: Run tests to verify they fail**

```bash
go test ./internal/user/application/ -v
```

Expected: FAIL — handlers not defined.

- [ ] **Step 5: Implement handlers**

Create `internal/user/application/handler.go`:

```go
package application

import (
	"context"
	"errors"

	"github.com/go-jimu/components/mediator"
	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/user/domain"
)

var (
	ErrEmailAlreadyExists    = errors.New("email already registered")
	ErrUsernameAlreadyExists = errors.New("username already taken")
	ErrInvalidCredentials    = errors.New("invalid email or password")
)

// --- Register ---

type CommandRegisterUserHandler struct {
	repo      domain.Repository
	queryRepo QueryRepository
	tokenSvc  TokenService
}

func NewCommandRegisterUserHandler(
	repo domain.Repository,
	queryRepo QueryRepository,
	tokenSvc TokenService,
) *CommandRegisterUserHandler {
	return &CommandRegisterUserHandler{repo: repo, queryRepo: queryRepo, tokenSvc: tokenSvc}
}

func (h *CommandRegisterUserHandler) Handle(ctx context.Context, cmd *CommandRegisterUser) (*UserTokenDTO, error) {
	exists, err := h.queryRepo.ExistsByEmail(ctx, cmd.Email)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if exists {
		return nil, ErrEmailAlreadyExists
	}

	exists, err = h.queryRepo.ExistsByUsername(ctx, cmd.Username)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if exists {
		return nil, ErrUsernameAlreadyExists
	}

	user, err := domain.NewUser(cmd.Username, cmd.Email, cmd.Password)
	if err != nil {
		return nil, err
	}

	if err := h.repo.Save(ctx, user); err != nil {
		return nil, oops.Wrap(err)
	}

	user.Events.Raise(mediator.Default())

	token, err := h.tokenSvc.Generate(user.ID)
	if err != nil {
		return nil, oops.Wrap(err)
	}

	return &UserTokenDTO{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email.String(),
		Token:    token,
	}, nil
}

// --- Login ---

type CommandLoginHandler struct {
	repo     domain.Repository
	tokenSvc TokenService
}

func NewCommandLoginHandler(repo domain.Repository, tokenSvc TokenService) *CommandLoginHandler {
	return &CommandLoginHandler{repo: repo, tokenSvc: tokenSvc}
}

func (h *CommandLoginHandler) Handle(ctx context.Context, cmd *CommandLogin) (*UserTokenDTO, error) {
	email, err := domain.NewEmail(cmd.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	user, err := h.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !user.PasswordHash.Verify(cmd.Password) {
		return nil, ErrInvalidCredentials
	}

	token, err := h.tokenSvc.Generate(user.ID)
	if err != nil {
		return nil, oops.Wrap(err)
	}

	return &UserTokenDTO{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email.String(),
		Token:    token,
	}, nil
}
```

- [ ] **Step 6: Write Application service struct**

Create `internal/user/application/application.go`:

```go
package application

type Application struct {
	Commands Commands
}

type Commands struct {
	Register *CommandRegisterUserHandler
	Login    *CommandLoginHandler
}

func NewApplication(
	repo domain.Repository,
	queryRepo QueryRepository,
	tokenSvc TokenService,
) *Application {
	return &Application{
		Commands: Commands{
			Register: NewCommandRegisterUserHandler(repo, queryRepo, tokenSvc),
			Login:    NewCommandLoginHandler(repo, tokenSvc),
		},
	}
}
```

Wait — `application.go` imports `domain`. Let me add the import. Actually, the file references `domain.Repository` so it needs the import. Let me write it properly.

Update `internal/user/application/application.go` — include the import:

```go
package application

import "github.com/jacexh/fireman/internal/user/domain"

type Application struct {
	Commands Commands
}

type Commands struct {
	Register *CommandRegisterUserHandler
	Login    *CommandLoginHandler
}

func NewApplication(
	repo domain.Repository,
	queryRepo QueryRepository,
	tokenSvc TokenService,
) *Application {
	return &Application{
		Commands: Commands{
			Register: NewCommandRegisterUserHandler(repo, queryRepo, tokenSvc),
			Login:    NewCommandLoginHandler(repo, tokenSvc),
		},
	}
}
```

- [ ] **Step 7: Run tests to verify they pass**

```bash
go test ./internal/user/application/ -v
```

Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add internal/user/application/
git commit -m "feat: user application layer with register and login handlers"
```

---

### Task 8: User Bounded Context — Interface Layer + Module Assembly

**Files:**
- Create: `internal/user/interfaces/http/handler.go`
- Create: `internal/user/user.go`

- [ ] **Step 1: Write HTTP handlers**

Create `internal/user/interfaces/http/handler.go`:

```go
package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/user/application"
	"github.com/jacexh/fireman/internal/user/domain"
)

type Handler struct {
	app *application.Application
}

func NewHandler(app *application.Application) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Register(r chi.Router) {
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", h.register)
		r.Post("/login", h.login)
	})
}

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	var fieldErrors []httpsrv.FieldError
	if req.Username == "" {
		fieldErrors = append(fieldErrors, httpsrv.FieldError{Field: "username", Issue: "Required"})
	}
	if req.Email == "" {
		fieldErrors = append(fieldErrors, httpsrv.FieldError{Field: "email", Issue: "Required"})
	}
	if req.Password == "" {
		fieldErrors = append(fieldErrors, httpsrv.FieldError{Field: "password", Issue: "Required"})
	}
	if len(fieldErrors) > 0 {
		httpsrv.JSONValidationError(w, r, fieldErrors)
		return
	}

	dto, err := h.app.Commands.Register.Handle(r.Context(), &application.CommandRegisterUser{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		mapUserError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, dto)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	if req.Email == "" || req.Password == "" {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Email and password are required")
		return
	}

	dto, err := h.app.Commands.Login.Handle(r.Context(), &application.CommandLogin{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		mapUserError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, dto)
}

func mapUserError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, application.ErrEmailAlreadyExists):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, application.ErrUsernameAlreadyExists):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, application.ErrInvalidCredentials):
		httpsrv.JSONError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
	case errors.Is(err, domain.ErrInvalidEmail):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrWeakPassword):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrEmptyUsername):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	default:
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
```

- [ ] **Step 2: Write fx module assembly**

Create `internal/user/user.go`:

```go
package user

import (
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/user/application"
	"github.com/jacexh/fireman/internal/user/infrastructure/auth"
	"github.com/jacexh/fireman/internal/user/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/user/interfaces/http"
)

var Module = fx.Module(
	"domain.user",
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewQueryRepository),
	fx.Provide(auth.NewTokenService),
	fx.Provide(application.NewApplication),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server) {
		h.Register(srv.Router)
	}),
)
```

- [ ] **Step 3: Verify build**

```bash
go build ./internal/user/...
```

Expected: build succeeds.

- [ ] **Step 4: Commit**

```bash
git add internal/user/interfaces/ internal/user/user.go
git commit -m "feat: user interface layer and fx module assembly"
```

---

### Task 9: EnvVariable Bounded Context — Domain Layer

**Files:**
- Create: `internal/envvar/domain/error.go`
- Create: `internal/envvar/domain/valueobject.go`
- Create: `internal/envvar/domain/repository.go`
- Create: `internal/envvar/domain/envvar.go`
- Test: `internal/envvar/domain/envvar_test.go`

- [ ] **Step 1: Write domain errors**

Create `internal/envvar/domain/error.go`:

```go
package domain

import "errors"

var (
	ErrEmptyKey               = errors.New("key name must not be empty")
	ErrEmptyValue             = errors.New("value must not be empty")
	ErrInvalidScope           = errors.New("invalid scope")
	ErrConcurrentModification = errors.New("concurrent modification detected")
)
```

- [ ] **Step 2: Write value objects**

Create `internal/envvar/domain/valueobject.go`:

```go
package domain

type Scope int

const (
	ScopeGlobal  Scope = 0
	ScopePerTask Scope = 1
)

func NewScope(v int) (Scope, error) {
	switch Scope(v) {
	case ScopeGlobal, ScopePerTask:
		return Scope(v), nil
	default:
		return 0, ErrInvalidScope
	}
}

func (s Scope) String() string {
	switch s {
	case ScopeGlobal:
		return "global"
	case ScopePerTask:
		return "per-task"
	default:
		return "unknown"
	}
}
```

- [ ] **Step 3: Write repository interface**

Create `internal/envvar/domain/repository.go`:

```go
package domain

import "context"

type Repository interface {
	Get(ctx context.Context, id string) (*EnvVariable, error)
	Save(ctx context.Context, ev *EnvVariable) error
	Delete(ctx context.Context, id string) error
}
```

- [ ] **Step 4: Write failing tests**

Create `internal/envvar/domain/envvar_test.go`:

```go
package domain

import "testing"

func TestNewEnvVariable_Success(t *testing.T) {
	ev, err := NewEnvVariable("user-123", "API_KEY", "secret-value", ScopeGlobal)
	if err != nil {
		t.Fatalf("NewEnvVariable() error = %v", err)
	}
	if ev.ID == "" {
		t.Error("expected non-empty ID")
	}
	if ev.UserID != "user-123" {
		t.Errorf("UserID = %q, want %q", ev.UserID, "user-123")
	}
	if ev.Key != "API_KEY" {
		t.Errorf("Key = %q, want %q", ev.Key, "API_KEY")
	}
	if ev.Value != "secret-value" {
		t.Errorf("Value = %q, want %q", ev.Value, "secret-value")
	}
	if ev.Scope != ScopeGlobal {
		t.Errorf("Scope = %v, want %v", ev.Scope, ScopeGlobal)
	}
	if ev.Version != 0 {
		t.Errorf("Version = %d, want 0", ev.Version)
	}
}

func TestNewEnvVariable_EmptyKey(t *testing.T) {
	_, err := NewEnvVariable("user-123", "", "value", ScopeGlobal)
	if err != ErrEmptyKey {
		t.Errorf("expected ErrEmptyKey, got %v", err)
	}
}

func TestNewEnvVariable_EmptyValue(t *testing.T) {
	_, err := NewEnvVariable("user-123", "KEY", "", ScopeGlobal)
	if err != ErrEmptyValue {
		t.Errorf("expected ErrEmptyValue, got %v", err)
	}
}

func TestEnvVariable_UpdateValue(t *testing.T) {
	ev, _ := NewEnvVariable("user-123", "KEY", "old-value", ScopeGlobal)
	err := ev.UpdateValue("new-value")
	if err != nil {
		t.Fatalf("UpdateValue() error = %v", err)
	}
	if ev.Value != "new-value" {
		t.Errorf("Value = %q, want %q", ev.Value, "new-value")
	}
}

func TestEnvVariable_UpdateValue_Empty(t *testing.T) {
	ev, _ := NewEnvVariable("user-123", "KEY", "value", ScopeGlobal)
	err := ev.UpdateValue("")
	if err != ErrEmptyValue {
		t.Errorf("expected ErrEmptyValue, got %v", err)
	}
}
```

- [ ] **Step 5: Run tests to verify they fail**

```bash
go test ./internal/envvar/domain/ -v
```

Expected: FAIL — `NewEnvVariable` not defined.

- [ ] **Step 6: Implement EnvVariable aggregate root**

Create `internal/envvar/domain/envvar.go`:

```go
package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type EnvVariable struct {
	ID        string
	UserID    string
	Key       string
	Value     string // plaintext; encryption is an infrastructure concern
	Scope     Scope
	Version   int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewEnvVariable(userID, key, value string, scope Scope) (*EnvVariable, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, ErrEmptyKey
	}
	if value == "" {
		return nil, ErrEmptyValue
	}

	now := time.Now()
	return &EnvVariable{
		ID:        uuid.Must(uuid.NewV7()).String(),
		UserID:    userID,
		Key:       key,
		Value:     value,
		Scope:     scope,
		Version:   0,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (e *EnvVariable) UpdateValue(value string) error {
	if value == "" {
		return ErrEmptyValue
	}
	e.Value = value
	e.UpdatedAt = time.Now()
	return nil
}

func (e *EnvVariable) UpdateScope(scope Scope) {
	e.Scope = scope
	e.UpdatedAt = time.Now()
}
```

- [ ] **Step 7: Run tests to verify they pass**

```bash
go test ./internal/envvar/domain/ -v
```

Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add internal/envvar/domain/
git commit -m "feat: envvar domain layer with aggregate, value objects, repository interface"
```

---

### Task 10: EnvVariable Bounded Context — Infrastructure Layer

**Files:**
- Create: `internal/envvar/application/encryptor.go`
- Create: `internal/envvar/infrastructure/crypto/aes.go`
- Create: `internal/envvar/infrastructure/persistence/do.go`
- Create: `internal/envvar/infrastructure/persistence/converter.go`
- Create: `internal/envvar/infrastructure/persistence/repository.go`
- Create: `internal/envvar/infrastructure/persistence/query_repository.go`
- Create: `internal/envvar/application/query_repository.go`
- Create: `internal/envvar/application/dto.go`

- [ ] **Step 1: Write Encryptor interface in application layer**

Create `internal/envvar/application/encryptor.go`:

```go
package application

type Encryptor interface {
	Encrypt(plaintext string) (string, error)
	Decrypt(ciphertext string) (string, error)
}
```

- [ ] **Step 2: Write AES-GCM encryptor tests**

Create `internal/envvar/infrastructure/crypto/aes_test.go`:

```go
package crypto

import "testing"

func TestAESEncryptor_RoundTrip(t *testing.T) {
	enc, err := NewAESEncryptor("12345678901234567890123456789012") // 32 bytes
	if err != nil {
		t.Fatalf("NewAESEncryptor() error = %v", err)
	}
	plaintext := "my-secret-api-key-12345"
	ciphertext, err := enc.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt() error = %v", err)
	}
	if ciphertext == plaintext {
		t.Error("ciphertext should differ from plaintext")
	}
	decrypted, err := enc.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt() error = %v", err)
	}
	if decrypted != plaintext {
		t.Errorf("Decrypt() = %q, want %q", decrypted, plaintext)
	}
}

func TestAESEncryptor_InvalidKeyLength(t *testing.T) {
	_, err := NewAESEncryptor("short-key")
	if err == nil {
		t.Error("expected error for invalid key length")
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

```bash
go test ./internal/envvar/infrastructure/crypto/ -v
```

Expected: FAIL — `NewAESEncryptor` not defined.

- [ ] **Step 4: Implement AES-GCM encryptor**

Create `internal/envvar/infrastructure/crypto/aes.go`:

```go
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/jacexh/fireman/internal/envvar/application"
)

var _ application.Encryptor = (*aesEncryptor)(nil)

type aesEncryptor struct {
	gcm cipher.AEAD
}

func NewAESEncryptor(key string) (*aesEncryptor, error) {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return nil, fmt.Errorf("invalid encryption key: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &aesEncryptor{gcm: gcm}, nil
}

func (e *aesEncryptor) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, e.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := e.gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (e *aesEncryptor) Decrypt(ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	nonceSize := e.gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}
	nonce, encrypted := data[:nonceSize], data[nonceSize:]
	plaintext, err := e.gcm.Open(nil, nonce, encrypted, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}
```

- [ ] **Step 5: Run tests to verify they pass**

```bash
go test ./internal/envvar/infrastructure/crypto/ -v
```

Expected: PASS.

- [ ] **Step 6: Write DTOs and query repository interface**

Create `internal/envvar/application/dto.go`:

```go
package application

type EnvVarDTO struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	MaskedValue string `json:"maskedValue"`
	Scope       string `json:"scope"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}
```

Create `internal/envvar/application/query_repository.go`:

```go
package application

import "context"

type QueryRepository interface {
	ListByUserID(ctx context.Context, userID string) ([]*EnvVarDTO, error)
	ExistsByUserIDAndKey(ctx context.Context, userID, key string) (bool, error)
}
```

- [ ] **Step 7: Write persistence layer (DO, converter, repository, query repository)**

Create `internal/envvar/infrastructure/persistence/do.go`:

```go
package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type EnvVariableDO struct {
	ID             string             `xorm:"'id' pk"`
	UserID         string             `xorm:"'user_id'"`
	KeyName        string             `xorm:"'key_name'"`
	EncryptedValue string             `xorm:"'encrypted_value'"`
	Scope          int                `xorm:"'scope'"`
	Version        int                `xorm:"'version'"`
	CreatedAt      database.Timestamp `xorm:"'created_at'"`
	UpdatedAt      database.Timestamp `xorm:"'updated_at'"`
	DeletedAt      database.Timestamp `xorm:"'deleted_at' deleted"`
}

func (EnvVariableDO) TableName() string {
	return "env_variable"
}
```

Create `internal/envvar/infrastructure/persistence/converter.go`:

```go
package persistence

import (
	"github.com/jacexh/fireman/internal/envvar/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

func toEntity(do *EnvVariableDO, decryptedValue string) *domain.EnvVariable {
	return &domain.EnvVariable{
		ID:        do.ID,
		UserID:    do.UserID,
		Key:       do.KeyName,
		Value:     decryptedValue,
		Scope:     domain.Scope(do.Scope),
		Version:   do.Version,
		CreatedAt: do.CreatedAt.ToTime(),
		UpdatedAt: do.UpdatedAt.ToTime(),
	}
}

func toDO(ev *domain.EnvVariable, encryptedValue string) *EnvVariableDO {
	return &EnvVariableDO{
		ID:             ev.ID,
		UserID:         ev.UserID,
		KeyName:        ev.Key,
		EncryptedValue: encryptedValue,
		Scope:          int(ev.Scope),
		Version:        ev.Version,
		CreatedAt:      database.NewTimestamp(ev.CreatedAt),
		UpdatedAt:      database.NewTimestamp(ev.UpdatedAt),
	}
}
```

Create `internal/envvar/infrastructure/persistence/repository.go`:

```go
package persistence

import (
	"context"
	"database/sql"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/envvar/application"
	"github.com/jacexh/fireman/internal/envvar/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

var _ domain.Repository = (*envVarRepository)(nil)

type envVarRepository struct {
	db        *xorm.Engine
	encryptor application.Encryptor
}

func NewRepository(db *xorm.Engine, enc application.Encryptor) domain.Repository {
	return &envVarRepository{db: db, encryptor: enc}
}

func (r *envVarRepository) Get(ctx context.Context, id string) (*domain.EnvVariable, error) {
	var do EnvVariableDO
	has, err := r.db.Context(ctx).ID(id).Where("deleted_at = 0").Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, oops.With("id", id).Wrap(sql.ErrNoRows)
	}
	plaintext, err := r.encryptor.Decrypt(do.EncryptedValue)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	return toEntity(&do, plaintext), nil
}

func (r *envVarRepository) Save(ctx context.Context, ev *domain.EnvVariable) error {
	encrypted, err := r.encryptor.Encrypt(ev.Value)
	if err != nil {
		return oops.Wrap(err)
	}
	do := toDO(ev, encrypted)

	if ev.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		return oops.Wrap(err)
	}

	do.Version = ev.Version + 1
	affected, err := r.db.Context(ctx).
		Where("version = ? AND deleted_at = 0", ev.Version).
		ID(ev.ID).
		Cols("key_name", "encrypted_value", "scope", "version", "updated_at").
		Update(do)
	if err != nil {
		return oops.Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *envVarRepository) Delete(ctx context.Context, id string) error {
	now := database.NewTimestamp(time.Now())
	_, err := r.db.Context(ctx).
		ID(id).
		Where("deleted_at = 0").
		Cols("deleted_at").
		Update(&EnvVariableDO{DeletedAt: now})
	return oops.Wrap(err)
}
```

Note: ensure `"time"` is added to the import block of this file.
```

Note: add `"time"` to the imports for `Delete`.

Create `internal/envvar/infrastructure/persistence/query_repository.go`:

```go
package persistence

import (
	"context"
	"time"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/envvar/application"
	"github.com/jacexh/fireman/internal/envvar/domain"
)

var _ application.QueryRepository = (*envVarQueryRepository)(nil)

type envVarQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &envVarQueryRepository{db: db}
}

func (r *envVarQueryRepository) ListByUserID(ctx context.Context, userID string) ([]*application.EnvVarDTO, error) {
	var dos []EnvVariableDO
	err := r.db.Context(ctx).
		Where("user_id = ? AND deleted_at = 0", userID).
		OrderBy("created_at ASC").
		Find(&dos)
	if err != nil {
		return nil, oops.Wrap(err)
	}

	dtos := make([]*application.EnvVarDTO, len(dos))
	for i, do := range dos {
		dtos[i] = &application.EnvVarDTO{
			ID:          do.ID,
			Key:         do.KeyName,
			MaskedValue: maskValue(do.EncryptedValue),
			Scope:       domain.Scope(do.Scope).String(),
			CreatedAt:   do.CreatedAt.ToTime().Format(time.RFC3339),
			UpdatedAt:   do.UpdatedAt.ToTime().Format(time.RFC3339),
		}
	}
	return dtos, nil
}

func (r *envVarQueryRepository) ExistsByUserIDAndKey(ctx context.Context, userID, key string) (bool, error) {
	has, err := r.db.Context(ctx).Table("env_variable").
		Where("user_id = ? AND key_name = ? AND deleted_at = 0", userID, key).
		Exist()
	if err != nil {
		return false, oops.Wrap(err)
	}
	return has, nil
}

func maskValue(encrypted string) string {
	if len(encrypted) <= 8 {
		return "••••••••"
	}
	return encrypted[:4] + "••••••••"
}
```

- [ ] **Step 8: Verify build**

```bash
go build ./internal/envvar/...
```

Expected: build succeeds.

- [ ] **Step 9: Commit**

```bash
git add internal/envvar/application/ internal/envvar/infrastructure/ go.mod go.sum
git commit -m "feat: envvar infrastructure layer with AES encryption and persistence"
```

---

### Task 11: EnvVariable Bounded Context — Application Layer

**Files:**
- Create: `internal/envvar/application/command.go`
- Create: `internal/envvar/application/handler.go`
- Create: `internal/envvar/application/application.go`

- [ ] **Step 1: Write command definitions**

Create `internal/envvar/application/command.go`:

```go
package application

type CommandCreateEnvVar struct {
	UserID string
	Key    string
	Value  string
	Scope  int
}

type CommandUpdateEnvVar struct {
	UserID string
	ID     string
	Value  string
	Scope  int
}

type CommandDeleteEnvVar struct {
	UserID string
	ID     string
}
```

- [ ] **Step 2: Write query definitions**

Create `internal/envvar/application/query.go`:

```go
package application

type QueryListEnvVars struct {
	UserID string
}
```

- [ ] **Step 3: Write handlers**

Create `internal/envvar/application/handler.go`:

```go
package application

import (
	"context"
	"database/sql"
	"errors"

	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/envvar/domain"
)

var (
	ErrKeyAlreadyExists = errors.New("environment variable key already exists")
	ErrEnvVarNotFound   = errors.New("environment variable not found")
	ErrForbidden        = errors.New("not authorized to access this resource")
)

// --- Create ---

type CommandCreateEnvVarHandler struct {
	repo      domain.Repository
	queryRepo QueryRepository
}

func NewCommandCreateEnvVarHandler(repo domain.Repository, qr QueryRepository) *CommandCreateEnvVarHandler {
	return &CommandCreateEnvVarHandler{repo: repo, queryRepo: qr}
}

func (h *CommandCreateEnvVarHandler) Handle(ctx context.Context, cmd *CommandCreateEnvVar) (*EnvVarDTO, error) {
	scope, err := domain.NewScope(cmd.Scope)
	if err != nil {
		return nil, err
	}

	exists, err := h.queryRepo.ExistsByUserIDAndKey(ctx, cmd.UserID, cmd.Key)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if exists {
		return nil, ErrKeyAlreadyExists
	}

	ev, err := domain.NewEnvVariable(cmd.UserID, cmd.Key, cmd.Value, scope)
	if err != nil {
		return nil, err
	}

	if err := h.repo.Save(ctx, ev); err != nil {
		return nil, oops.Wrap(err)
	}

	return &EnvVarDTO{
		ID:          ev.ID,
		Key:         ev.Key,
		MaskedValue: "••••••••",
		Scope:       ev.Scope.String(),
	}, nil
}

// --- Update ---

type CommandUpdateEnvVarHandler struct {
	repo domain.Repository
}

func NewCommandUpdateEnvVarHandler(repo domain.Repository) *CommandUpdateEnvVarHandler {
	return &CommandUpdateEnvVarHandler{repo: repo}
}

func (h *CommandUpdateEnvVarHandler) Handle(ctx context.Context, cmd *CommandUpdateEnvVar) error {
	ev, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrEnvVarNotFound
		}
		return oops.Wrap(err)
	}

	if ev.UserID != cmd.UserID {
		return ErrForbidden
	}

	if err := ev.UpdateValue(cmd.Value); err != nil {
		return err
	}

	scope, err := domain.NewScope(cmd.Scope)
	if err != nil {
		return err
	}
	ev.UpdateScope(scope)

	return h.repo.Save(ctx, ev)
}

// --- Delete ---

type CommandDeleteEnvVarHandler struct {
	repo domain.Repository
}

func NewCommandDeleteEnvVarHandler(repo domain.Repository) *CommandDeleteEnvVarHandler {
	return &CommandDeleteEnvVarHandler{repo: repo}
}

func (h *CommandDeleteEnvVarHandler) Handle(ctx context.Context, cmd *CommandDeleteEnvVar) error {
	ev, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrEnvVarNotFound
		}
		return oops.Wrap(err)
	}

	if ev.UserID != cmd.UserID {
		return ErrForbidden
	}

	return h.repo.Delete(ctx, cmd.ID)
}

// --- List (Query) ---

type QueryListEnvVarsHandler struct {
	queryRepo QueryRepository
}

func NewQueryListEnvVarsHandler(qr QueryRepository) *QueryListEnvVarsHandler {
	return &QueryListEnvVarsHandler{queryRepo: qr}
}

func (h *QueryListEnvVarsHandler) Handle(ctx context.Context, q *QueryListEnvVars) ([]*EnvVarDTO, error) {
	return h.queryRepo.ListByUserID(ctx, q.UserID)
}
```

- [ ] **Step 4: Write Application struct**

Create `internal/envvar/application/application.go`:

```go
package application

import "github.com/jacexh/fireman/internal/envvar/domain"

type Application struct {
	Commands Commands
	Queries  Queries
}

type Commands struct {
	Create *CommandCreateEnvVarHandler
	Update *CommandUpdateEnvVarHandler
	Delete *CommandDeleteEnvVarHandler
}

type Queries struct {
	List *QueryListEnvVarsHandler
}

func NewApplication(repo domain.Repository, qr QueryRepository) *Application {
	return &Application{
		Commands: Commands{
			Create: NewCommandCreateEnvVarHandler(repo, qr),
			Update: NewCommandUpdateEnvVarHandler(repo),
			Delete: NewCommandDeleteEnvVarHandler(repo),
		},
		Queries: Queries{
			List: NewQueryListEnvVarsHandler(qr),
		},
	}
}
```

- [ ] **Step 5: Verify build**

```bash
go build ./internal/envvar/...
```

Expected: build succeeds.

- [ ] **Step 6: Commit**

```bash
git add internal/envvar/application/command.go internal/envvar/application/query.go internal/envvar/application/handler.go internal/envvar/application/application.go
git commit -m "feat: envvar application layer with CRUD handlers"
```

---

### Task 12: EnvVariable Bounded Context — Interface Layer + Module Assembly

**Files:**
- Create: `internal/envvar/interfaces/http/handler.go`
- Create: `internal/envvar/envvar.go`

- [ ] **Step 1: Write HTTP handlers**

Create `internal/envvar/interfaces/http/handler.go`:

```go
package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/envvar/application"
	"github.com/jacexh/fireman/internal/envvar/domain"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

type Handler struct {
	app *application.Application
	cfg *config.Config
}

func NewHandler(app *application.Application, cfg *config.Config) *Handler {
	return &Handler{app: app, cfg: cfg}
}

func (h *Handler) Register(r chi.Router) {
	r.Route("/api/v1/env-vars", func(r chi.Router) {
		r.Use(httpsrv.AuthRequired(&h.cfg.Auth))
		r.Get("/", h.list)
		r.Post("/", h.create)
		r.Put("/{id}", h.update)
		r.Delete("/{id}", h.delete)
	})
}

type createRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Scope int    `json:"scope"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	dto, err := h.app.Commands.Create.Handle(r.Context(), &application.CommandCreateEnvVar{
		UserID: userID,
		Key:    req.Key,
		Value:  req.Value,
		Scope:  req.Scope,
	})
	if err != nil {
		mapEnvVarError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, dto)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())
	dtos, err := h.app.Queries.List.Handle(r.Context(), &application.QueryListEnvVars{
		UserID: userID,
	})
	if err != nil {
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, dtos)
}

type updateRequest struct {
	Value string `json:"value"`
	Scope int    `json:"scope"`
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req updateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	err := h.app.Commands.Update.Handle(r.Context(), &application.CommandUpdateEnvVar{
		UserID: userID,
		ID:     id,
		Value:  req.Value,
		Scope:  req.Scope,
	})
	if err != nil {
		mapEnvVarError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.Delete.Handle(r.Context(), &application.CommandDeleteEnvVar{
		UserID: userID,
		ID:     id,
	})
	if err != nil {
		mapEnvVarError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func mapEnvVarError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, application.ErrKeyAlreadyExists):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, application.ErrEnvVarNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, application.ErrForbidden):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "Resource not found")
	case errors.Is(err, domain.ErrEmptyKey):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrEmptyValue):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrInvalidScope):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	default:
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
```

- [ ] **Step 2: Write fx module assembly**

Create `internal/envvar/envvar.go`:

```go
package envvar

import (
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/envvar/application"
	"github.com/jacexh/fireman/internal/envvar/infrastructure/crypto"
	"github.com/jacexh/fireman/internal/envvar/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/envvar/interfaces/http"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

var Module = fx.Module(
	"domain.envvar",
	fx.Provide(func(cfg *config.Config) (application.Encryptor, error) {
		return crypto.NewAESEncryptor(cfg.Encryption.Key)
	}),
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewQueryRepository),
	fx.Provide(application.NewApplication),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server) {
		h.Register(srv.Router)
	}),
)
```

- [ ] **Step 3: Verify build**

```bash
go build ./internal/envvar/...
```

Expected: build succeeds.

- [ ] **Step 4: Commit**

```bash
git add internal/envvar/interfaces/ internal/envvar/envvar.go
git commit -m "feat: envvar interface layer and fx module assembly"
```

---

### Task 13: Main Entry Point + fx Wiring

**Files:**
- Create: `cmd/server/main.go`

- [ ] **Step 1: Write main.go**

Create `cmd/server/main.go`:

```go
package main

import (
	"log/slog"
	"os"

	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/envvar"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/user"
)

func main() {
	cfgPath := "configs/default.yml"
	if p := os.Getenv("FIREMAN_CONFIG"); p != "" {
		cfgPath = p
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		slog.Error("failed to load config", slog.Any("error", err))
		os.Exit(1)
	}

	app := fx.New(
		fx.Supply(cfg),
		fx.Provide(database.NewEngine),
		fx.Provide(httpsrv.NewServer),
		user.Module,
		envvar.Module,
	)

	app.Run()
}
```

- [ ] **Step 2: Verify build**

```bash
cd /home/xuhao/fireman
go mod tidy
go build ./cmd/server/
```

Expected: build succeeds, producing `server` binary.

- [ ] **Step 3: Commit**

```bash
git add cmd/server/ go.mod go.sum
git commit -m "feat: main entry point with fx wiring for user and envvar modules"
```

---

### Task 14: End-to-End Smoke Test

**Files:**
- Create: none (manual verification)

- [ ] **Step 1: Ensure MySQL is available and create database**

```bash
mysql -u root -proot -e "CREATE DATABASE IF NOT EXISTS fireman DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -u root -proot fireman < scripts/sql/001_create_user.sql
mysql -u root -proot fireman < scripts/sql/002_create_env_variable.sql
```

- [ ] **Step 2: Start the server**

```bash
cd /home/xuhao/fireman
go run ./cmd/server/
```

Expected: log output showing "http server starting" on `:8080`.

- [ ] **Step 3: Test health endpoint**

```bash
curl -s http://localhost:8080/health | jq .
```

Expected:
```json
{
  "data": { "status": "healthy" },
  "meta": { "requestId": "..." }
}
```

- [ ] **Step 4: Test register**

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123"}' | jq .
```

Expected: `201 Created` with `data.token` present.

- [ ] **Step 5: Test login**

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}' | jq .
```

Expected: `200 OK` with `data.token` present.

- [ ] **Step 6: Test env-vars CRUD (using token from login)**

```bash
TOKEN="<token from login>"

# Create
curl -s -X POST http://localhost:8080/api/v1/env-vars \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"key":"ANTHROPIC_API_KEY","value":"sk-ant-xxx","scope":0}' | jq .

# List
curl -s http://localhost:8080/api/v1/env-vars \
  -H "Authorization: Bearer $TOKEN" | jq .

# Delete (use id from create response)
curl -s -X DELETE http://localhost:8080/api/v1/env-vars/<id> \
  -H "Authorization: Bearer $TOKEN"
```

Expected: all operations succeed with correct status codes.

- [ ] **Step 7: Final commit with any fixes**

```bash
git add -A
git commit -m "feat: complete Plan 1 - backend foundation with user auth and env var management"
```
