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
	ListArticles(ctx context.Context, p ListParams) ([]*Article, error)
	AuthorIDsByName(ctx context.Context, name string) ([]int64, error)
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

// ListArticlesParams are the HTTP-level inputs: an optional author name
// (not unique — fans out to all matching author ids) and a keyword.
type ListArticlesParams struct {
	Limit         int
	LastCreatedAt time.Time
	LastID        int64
	Author        string
	Keyword       string
}

func (s *Service) ListArticles(ctx context.Context, p ListArticlesParams) ([]*Article, error) {
	var authorIDs []int64
	if p.Author != "" {
		ids, err := s.repo.AuthorIDsByName(ctx, p.Author)
		if err != nil {
			return nil, err
		}
		// Name matched no author: skip the articles query entirely.
		if len(ids) == 0 {
			return []*Article{}, nil
		}
		authorIDs = ids
	}

	return s.repo.ListArticles(ctx, ListParams{
		Limit:         p.Limit,
		LastCreatedAt: p.LastCreatedAt,
		LastID:        p.LastID,
		AuthorIDs:     authorIDs,
		Keyword:       p.Keyword,
	})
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
