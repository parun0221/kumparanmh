# Architectural Decisions

## 1. Data Access (No ORM)
Decision: Use `database/sql` directly.
Reason: Mandatory requirement for assessment; allows fine-grained control over query execution and performance optimization (e.g., specific index usage).

## 2. Pagination Strategy
Decision: Keyset Pagination (`(created_at, id) < ($1, $2)`).
Reason: Scalability requirement (1M+ articles). Avoids `OFFSET` performance degradation in read-heavy workloads.

## 3. Keyword Search
Decision: PostgreSQL `ILIKE` with `pg_trgm` GIN Indexes.
Reason: Supports multilingual content without an external search engine (e.g., OpenSearch/ElasticSearch). Highly efficient for read-heavy workloads with bursty traffic.

## 4. Caching Strategy
Decision: Database-level optimization (indexes + connection pool) only.
Reason: YAGNI (You Ain't Gonna Need It). Complexity of cache consistency is not justified given the performance of the current indexed query execution.
