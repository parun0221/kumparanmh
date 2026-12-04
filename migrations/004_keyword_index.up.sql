-- Keyword search (ILIKE '%kw%') over multilingual title/body:
-- pg_trgm GIN indexes let Postgres answer these without a full scan.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX articles_title_trgm ON articles USING gin (title gin_trgm_ops);
CREATE INDEX articles_body_trgm ON articles USING gin (body gin_trgm_ops);
