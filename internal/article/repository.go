package article

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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

// ListParams are the filters and pagination cursor for ListArticles.
type ListParams struct {
	Limit         int
	LastCreatedAt time.Time
	LastID        int64
	AuthorIDs     []int64 // nil = no author filter
	Keyword       string  // empty = no keyword filter
}

func (r *Repository) ListArticles(ctx context.Context, p ListParams) ([]*Article, error) {
	if p.Limit <= 0 || p.Limit > 100 {
		p.Limit = 10
	}

	conds := make([]string, 0, 3)
	args := make([]interface{}, 0, 5)

	if !p.LastCreatedAt.IsZero() {
		args = append(args, p.LastCreatedAt, p.LastID)
		conds = append(conds, fmt.Sprintf("(created_at, id) < ($%d, $%d)", len(args)-1, len(args)))
	}

	if len(p.AuthorIDs) > 0 {
		placeholders := make([]string, len(p.AuthorIDs))
		for i, id := range p.AuthorIDs {
			args = append(args, id)
			placeholders[i] = fmt.Sprintf("$%d", len(args))
		}
		conds = append(conds, "author_id IN ("+strings.Join(placeholders, ", ")+")")
	}

	if p.Keyword != "" {
		args = append(args, "%"+p.Keyword+"%")
		n := len(args)
		conds = append(conds, fmt.Sprintf("(title ILIKE $%d OR body ILIKE $%d)", n, n))
	}

	query := "SELECT id, author_id, title, body, created_at, updated_at FROM articles"
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	args = append(args, p.Limit)
	query += " ORDER BY created_at DESC, id DESC LIMIT $" + fmt.Sprint(len(args))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query articles: %w", err)
	}
	defer rows.Close()

	articles := make([]*Article, 0, p.Limit)
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.AuthorID, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan article: %w", err)
		}
		articles = append(articles, &a)
	}
	return articles, nil
}

// AuthorIDsByName returns the ids of all authors whose name matches,
// case-insensitively. Names are not unique, so a name maps to a set.
func (r *Repository) AuthorIDsByName(ctx context.Context, name string) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id FROM authors WHERE lower(name) = lower($1) ORDER BY id", name)
	if err != nil {
		return nil, fmt.Errorf("query authors: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan author: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, nil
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
