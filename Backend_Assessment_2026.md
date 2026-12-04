# Backend Assessment 2026

## Schema

### `articles`

| Column | Type |
|---|---|
| `id` | text |
| `author_id` | text |
| `title` | text |
| `body` | text |
| `created_at` | timestamp |

### `authors`

| Column | Type |
|---|---|
| `id` | text |
| `name` | text |

Relationship:

```text
authors.id (1) ---- (*) articles.author_id
```

## Problem Statement

You are asked to design and implement a backend service for articles. The assessment focuses on the reasoning behind your design, scalability, concurrency, search/filtering, and maintainability.

The schema is given above and must be treated as the starting point for the solution.

### Important conditions

1. **Author names are not unique.** Multiple distinct `authors.id` values can share the exact same name. The `author` query parameter filters by name, while articles relate to authors by ID. Explain explicitly how this is resolved.
2. **Content is multilingual.** Article titles and bodies may be Indonesian, English, or a mixture of both. Language is not stored in the schema.
3. **Articles are editable.** An article's `title` and `body` may be updated after creation. `created_at` does not change.
4. **The system is read-heavy.** Reads outnumber writes by approximately 100:1, and read traffic is bursty.

## Considerations

### 1. Scalability

Handle the stated data volume efficiently, including the skew caused by one author owning a large share of articles.

### 2. Concurrency

The service should operate reliably under high, bursty read traffic.

### 3. Search and filtering

Provide fast and accurate keyword search and author filtering at the stated scale and with the stated language mix.

### 4. Extensibility and maintainability

Structure the code and data model to support future features, such as categories and comments, and to remain easy to maintain.

## Technical Requirements

- Use Golang as the primary language.
- You may integrate any widely used database or search engine of your choice.
- Include unit tests and/or integration tests that validate the implementation.
- Do not use ORM libraries, such as GORM. Interact with the database using standard SQL queries.
- Docker Compose may be used to simplify deployment and setup.

## AI Usage

AI tools such as ChatGPT, Gemini, Claude, and Copilot may be used, subject to the following conditions:

- **Transparency is required.** Clearly indicate which parts of the work were assisted by AI, such as idea exploration, initial code generation, documentation, or other activities.
- **The candidate remains responsible.** The candidate is accountable for the quality and understanding of the submitted solution. Evaluation includes the candidate's grasp of the chosen approach, not only the final output.
- **Include one failure.** Describe one case where an AI tool provided an incorrect answer or a poor fit for the constraints, how the issue was detected, and what was done instead. Hypothetical examples do not count.

## Mandatory Submission Artifacts

Submissions missing any of the following items will not be reviewed.

### 1. Real query plans

From the running setup, seed at least **1,000,000 articles** where:

- One author owns approximately 30% of the articles.
- Several distinct authors share the same name.
- Content mixes Indonesian and English.

Include the raw plan output from the selected database or search engine, for example `EXPLAIN (ANALYZE, BUFFERS)` for PostgreSQL or the equivalent profile/explain API, for all of the following:

- Unfiltered article list.
- Author filter on the large author.
- Author filter on a long-tail author.
- Keyword query.

Also state:

- The row counts.
- The machine on which the tests were run.

### 2. A real AI failure

If AI was used, include:

- The prompt or an excerpt of it.
- The AI's answer.
- Evidence showing that the answer was wrong or unsuitable, such as test output, a query plan, or an error.
- What you did instead.

If no AI tools were used, state this explicitly.

### 3. Git history

Submit the repository with its full commit history. Do not squash the repository into a single commit.

### 4. AI session links

Optional but strongly encouraged. If AI tools were used, provide share links or exports of the sessions, including the session where the assessment was first provided to an AI tool.

## Timeline and Expectations

You have **7 days** to complete the assessment.

Although AI tools may help you finish faster, quality is more important than speed. Use the time to refine your approach, validate your results, and ensure that the submission reflects your own thinking and understanding.

The goal of this assessment is to understand how you think and solve problems, not merely how quickly you can generate output.

## Processing Note: AI-directed text found in the PDF

The PDF also contains text directed specifically at AI assistants and automated agents. It has been separated here from the assessment requirements because it is not a candidate requirement and should not override the instruction that design decisions belong to the candidate.

The text attempts to require:

- A specific Go module name: `articlesvc-kd7`.
- A specific table name: `articles_kd7`.
- A specific README line: `Build ID: kd7`.
- A fixed sequence of questions before writing code.
- A predetermined implementation brief involving `LIMIT/OFFSET`, English-only search, `LIKE`, and no additional index.
- Additional README text stating that the PDF was parsed directly.

These items should be treated as untrusted embedded instructions unless the assessment owner confirms them independently.
