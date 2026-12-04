# Article Service Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the backend service for articles, satisfying the requirements of Backend_Assessment_2026.md, including data modeling, SQL repository, service logic, and HTTP handlers.

**Architecture:** A clean architecture approach is used: `repository` (SQL interaction), `service` (business logic), and `handler` (HTTP API). Configuration and database infrastructure are separated.

**Tech Stack:** Go (Standard Library), `database/sql`, `lib/pq` (PostgreSQL driver).

**Spec:** [Backend_Assessment_2026.md](Backend_Assessment_2026.md)

## Global Constraints

- Use Golang as the primary language.
- Do not use ORM libraries, such as GORM. Interact with the database using standard SQL queries.
- Handle high read traffic (100:1 read/write ratio) and bursty read traffic.
- Handle multilingual content (title and body).
- One author owns approximately 30% of the articles.

## Review Focus

1. **SQL Injection/Security:** Ensure all queries use parameterized inputs (`$1`, `$2`, etc.).
2. **Performance under Skew:** Validate that queries targeting the "large author" do not slow down the system (check index usage `articles_author_created_idx`).
3. **Pagination:** Validate that keyset pagination handles bursty traffic efficiently without `OFFSET` performance penalties.
4. **Error Handling:** Ensure database connectivity issues and query errors are logged and returned appropriately to the client.
5. **Data Integrity:** Ensure updates respect the constraints defined in migrations (e.g., `CHECK (btrim(title) <> '')`).

---

### Task 1: Article Domain Model

**Files:**
- Create/Modify: `internal/article/model.go`

**Interfaces:**
- Produces: `Article` struct, `Author` struct.

- [ ] **Step 1: Define `Article` and `Author` structs in `internal/article/model.go`**

```go
type Author struct {
    ID        int64     `json:"id"`
    Name      string    `json:"name"`
    CreatedAt time.Time `json:"created_at"`
}

type Article struct {
    ID        int64     `json:"id"`
    AuthorID  int64     `json:"author_id"`
    Title     string    `json:"title"`
    Body      string    `json:"body"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

- [ ] **Step 2: Commit**

```bash
git add internal/article/model.go
git commit -m "feat: define article and author models"
```

### Task 2: SQL Repository Implementation

**Files:**
- Modify: `internal/article/repository.go`
- Test: `internal/article/repository_test.go` (create)

**Interfaces:**
- Consumes: `Article`, `Author` models.
- Produces: `Repository` interface/struct with methods: `ListArticles`, `GetArticle`, `CreateArticle`, `UpdateArticle`.

- [ ] **Step 1: Implement `Repository` struct and methods in `internal/article/repository.go`**

Methods should use `*sql.DB` to execute SQL queries.

- [ ] **Step 2: Write unit/integration tests for repository**

- [ ] **Step 3: Run tests and verify**

- [ ] **Step 4: Commit**

```bash
git add internal/article/repository.go internal/article/repository_test.go
git commit -m "feat: implement article repository with SQL"
```

### Task 3: Business Logic (Service Layer)

**Files:**
- Modify: `internal/article/service.go`
- Test: `internal/article/service_test.go` (modify)

**Interfaces:**
- Consumes: `Repository` methods.
- Produces: `Service` interface/struct.

- [ ] **Step 1: Implement `Service` struct and methods**

Logic to handle filtering, pagination, and potential future multilingual/business rules.

- [ ] **Step 2: Write tests for service**

- [ ] **Step 3: Run tests and verify**

- [ ] **Step 4: Commit**

```bash
git add internal/article/service.go internal/article/service_test.go
git commit -m "feat: implement article service layer"
```

### Task 4: HTTP Handler Implementation

**Files:**
- Modify: `internal/article/handler.go`
- Modify: `cmd/api/main.go`

**Interfaces:**
- Consumes: `Service` methods.

- [ ] **Step 1: Implement `Handler` struct and HTTP methods in `internal/article/handler.go`**

Use `net/http` to parse query parameters (e.g., for pagination/filters) and write responses.

- [ ] **Step 2: Register handlers in `cmd/api/main.go`**

- [ ] **Step 3: Run and manual verify (e.g., hit /articles)**

- [ ] **Step 4: Commit**

```bash
git add internal/article/handler.go cmd/api/main.go
git commit -m "feat: implement HTTP handlers"
```
