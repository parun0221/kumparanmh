package article

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type DBExecutor interface {
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
}

type Repository struct {
	db DBExecutor
}

func NewRepository(db DBExecutor) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListArticles(ctx context.Context, limit int, lastCreatedAt time.Time, lastID int64) ([]*Article, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	query := `SELECT id, author_id, title, body, created_at, updated_at FROM articles`
	args := []interface{}{}

	if !lastCreatedAt.IsZero() {
		query += ` WHERE (created_at, id) < ($1, $2)`
		args = append(args, lastCreatedAt, lastID)
	}

	query += ` ORDER BY created_at DESC, id DESC LIMIT $` + fmt.Sprint(len(args)+1)
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query articles: %w", err)
	}
	defer rows.Close()

	var articles []*Article
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.AuthorID, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan article: %w", err)
		}
		articles = append(articles, &a)
	}
	return articles, nil
}

func (r *Repository) GetArticle(ctx context.Context, id int64) (*Article, error) {
	var a Article
	err := r.db.QueryRowContext(ctx, "SELECT id, author_id, title, body, created_at, updated_at FROM articles WHERE id = $1", id).
		Scan(&a.ID, &a.AuthorID, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("article not found: %w", err)
		}
		return nil, fmt.Errorf("query article: %w", err)
	}
	return &a, nil
}

func (r *Repository) CreateArticle(ctx context.Context, a *Article) error {
	if a.Title == "" || a.Body == "" {
		return fmt.Errorf("title and body are required")
	}

	err := r.db.QueryRowContext(ctx,
		"INSERT INTO articles (author_id, title, body, created_at, updated_at) VALUES ($1, $2, $3, NOW(), NOW()) RETURNING id, created_at, updated_at",
		a.AuthorID, a.Title, a.Body).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert article: %w", err)
	}
	return nil
}

func (r *Repository) UpdateArticle(ctx context.Context, a *Article) error {
	if a.Title == "" || a.Body == "" {
		return fmt.Errorf("title and body are required")
	}

	// Cannot update author_id
	res, err := r.db.ExecContext(ctx,
		"UPDATE articles SET title = $1, body = $2, updated_at = NOW() WHERE id = $3",
		a.Title, a.Body, a.ID)
	if err != nil {
		return fmt.Errorf("update article: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("article not found")
	}
	return nil
}
