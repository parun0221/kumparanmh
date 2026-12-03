package article

import (
	"context"
	"database/sql"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListArticles(ctx context.Context) ([]*Article, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, author_id, title, body, created_at, updated_at FROM articles")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []*Article
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.AuthorID, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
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
		return nil, err
	}
	return &a, nil
}

func (r *Repository) CreateArticle(ctx context.Context, a *Article) error {
	a.CreatedAt = time.Now()
	a.UpdatedAt = time.Now()
	err := r.db.QueryRowContext(ctx,
		"INSERT INTO articles (author_id, title, body, created_at, updated_at) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		a.AuthorID, a.Title, a.Body, a.CreatedAt, a.UpdatedAt).Scan(&a.ID)
	return err
}

func (r *Repository) UpdateArticle(ctx context.Context, a *Article) error {
	a.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx,
		"UPDATE articles SET author_id = $1, title = $2, body = $3, updated_at = $4 WHERE id = $5",
		a.AuthorID, a.Title, a.Body, a.UpdatedAt, a.ID)
	return err
}
