# Article Backend Service

Backend service for articles assessment (Kumparan).

## Architecture
- **Language:** Go (1.27+)
- **Database:** PostgreSQL (16)
- **Search:** Native PostgreSQL (ILIKE + Trigram GIN)
- **Architecture:** Layered (Handler -> Service -> Repository)
- **Pagination:** Keyset (`created_at`, `id`)

## Getting Started

### Prerequisites
- Docker & Docker Compose

### Running the App
```bash
# Start all services
docker compose up -d

# Run tests in container
docker compose run --rm api go test ./internal/article/...
```

### API Endpoints

- `GET /health` - Service status
- `GET /articles` - List articles
    - ?`limit`: Number of items per page
    - ?`cursor`: Pagination cursor
    - ?`author`: Filter by author name
    - ?`q`: Search keyword in title or body
- `GET /articles/get?id=...` - Get article detail
- `POST /articles` - Create article
    - JSON: `{"author_id": 1, "title": "...", "body": "..."}`
- `PUT /articles/update?id=...` - Update article
    - JSON: `{"title": "...", "body": "..."}`

## Documentation
- [Architectural Decisions](docs/DECISIONS.md)
- [Query Performance Plans](docs/QUERY_PLANS.md)
- [AI Transparency Report](docs/AI_USAGE.md)
