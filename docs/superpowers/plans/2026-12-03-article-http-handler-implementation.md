# HTTP Handler Implementation Plan

**Goal:** Implement HTTP handlers for the article service and register them in the API.

**Architecture:** Use a handler struct in `internal/article/handler.go` to wrap the `ArticleService`. Register routes in `cmd/api/main.go` using `http.NewServeMux`.

**Tech Stack:** Golang, `net/http`

**Spec:** `D:\DEV\0.JOB\4.kumparan-mh\.superpowers\sdd\2026-12-03-article-service-implementation\task-4-brief.md`

## Global Constraints
- Golang, no ORM.
- Adhere to project performance constraints.
- Clean separation of concerns.

## Review Focus
- Invalid input handling in POST/PUT (expect 400 Bad Request).
- Pagination parameter parsing in GET /articles (default/limit).
- Error handling in service calls (map service errors to 500 or 400).
- Article not found in GET/PUT (expect 404 Not Found).
- Service unavailability (internal server error).

---

### Task 1: Implement HTTP Handlers

**Files:**
- Modify: `internal/article/handler.go`

**Interfaces:**
- Consumes: `Service` from `internal/article/service.go`

- [ ] **Step 1: Define `Handler` struct and `NewHandler` in `internal/article/handler.go`**
- [ ] **Step 2: Implement `ListArticles` handler**
- [ ] **Step 3: Implement `GetArticle` handler**
- [ ] **Step 4: Implement `CreateArticle` handler**
- [ ] **Step 5: Implement `UpdateArticle` handler**

### Task 2: Register Routes

**Files:**
- Modify: `cmd/api/main.go`

- [ ] **Step 1: Initialize `ArticleService` and `Handler` in `main.go`**
- [ ] **Step 2: Register handlers with `mux`**

### Task 3: Verification and Documentation

- [ ] **Step 1: Manual verification**
- [ ] **Step 2: Update report `D:\DEV\0.JOB\4.kumparan-mh\.superpowers\sdd\2026-12-03-article-service-implementation\task-4-report.md`**
- [ ] **Step 3: Commit**
