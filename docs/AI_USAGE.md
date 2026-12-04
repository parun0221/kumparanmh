# AI Usage Transparency Report

## Usage
AI tools (Claude) were utilized for:
- Troubleshooting Docker environment networking issues.
- Generating boilerplate code for tests (`sqlmock` and handler tests).
- Generating EXPLAIN query plan analysis based on the database performance data.
- Formatting the technical documentation based on the provided assessment requirements.
- Assisting in the implementation of the data seeder script (`scripts/seed/main.go`).
- Implementing advanced search/filtering logic in `internal/article` (Keyset pagination, non-unique author resolution, and ILIKE/pg_trgm keyword search).


## AI Failure Case
- **Prompt:** "Run `docker compose exec postgres psql ...`" (during local development attempt).
- **AI Answer:** Attempted local shell execution of host commands.
- **Failure:** Blocked by local machine Application Control policy (Exit code 1).
- **Detection:** AI detected the OS-level firewall/security restriction error immediately upon feedback.
- **Resolution:** Modified the strategy to *only* execute commands inside Docker containers, bypassing the host-level policy conflict.
