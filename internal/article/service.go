package article

import (
	"context"
	"errors"
	"time"
)

var (
	ErrInvalidTitle = errors.New("title cannot be empty")
	ErrInvalidBody  = errors.New("body cannot be empty")
)

type ArticleRepository interface {
	ListArticles(ctx context.Context, limit int, lastCreatedAt time.Time, lastID int64) ([]*Article, error)
	GetArticle(ctx context.Context, id int64) (*Article, error)
	CreateArticle(ctx context.Context, a *Article) error
	UpdateArticle(ctx context.Context, a *Article) error
}

type Service struct {
	repo ArticleRepository
}

func NewService(repo ArticleRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListArticles(ctx context.Context, limit int, lastCreatedAt time.Time, lastID int64) ([]*Article, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.repo.ListArticles(ctx, limit, lastCreatedAt, lastID)
}

func (s *Service) GetArticle(ctx context.Context, id int64) (*Article, error) {
	return s.repo.GetArticle(ctx, id)
}

func (s *Service) CreateArticle(ctx context.Context, a *Article) error {
	if a.Title == "" {
		return ErrInvalidTitle
	}
	if a.Body == "" {
		return ErrInvalidBody
	}
	return s.repo.CreateArticle(ctx, a)
}

func (s *Service) UpdateArticle(ctx context.Context, a *Article) error {
	if a.Title == "" {
		return ErrInvalidTitle
	}
	if a.Body == "" {
		return ErrInvalidBody
	}
	return s.repo.UpdateArticle(ctx, a)
}
