package article

import (
	"context"
	"reflect"
	"testing"
)

type mockRepository struct {
	listArticlesFunc    func(ctx context.Context, p ListParams) ([]*Article, error)
	authorIDsByNameFunc func(ctx context.Context, name string) ([]int64, error)
	getArticleFunc      func(ctx context.Context, id int64) (*Article, error)
	createArticleFunc   func(ctx context.Context, a *Article) error
	updateArticleFunc   func(ctx context.Context, a *Article) error
}

func (m *mockRepository) ListArticles(ctx context.Context, p ListParams) ([]*Article, error) {
	return m.listArticlesFunc(ctx, p)
}
func (m *mockRepository) AuthorIDsByName(ctx context.Context, name string) ([]int64, error) {
	return m.authorIDsByNameFunc(ctx, name)
}
func (m *mockRepository) GetArticle(ctx context.Context, id int64) (*Article, error) {
	return m.getArticleFunc(ctx, id)
}
func (m *mockRepository) CreateArticle(ctx context.Context, a *Article) error {
	return m.createArticleFunc(ctx, a)
}
func (m *mockRepository) UpdateArticle(ctx context.Context, a *Article) error {
	return m.updateArticleFunc(ctx, a)
}

func TestService_ListArticles(t *testing.T) {
	articles := []*Article{{ID: 1, Title: "Test"}}
	repo := &mockRepository{
		listArticlesFunc: func(ctx context.Context, p ListParams) ([]*Article, error) {
			return articles, nil
		},
	}
	svc := NewService(repo)
	res, err := svc.ListArticles(context.Background(), ListArticlesParams{Limit: 10})
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if !reflect.DeepEqual(res, articles) {
		t.Errorf("expected %v, got %v", articles, res)
	}
}

func TestService_ListArticles_WithAuthorName(t *testing.T) {
	articles := []*Article{{ID: 1, AuthorID: 3, Title: "Test"}}
	repo := &mockRepository{
		authorIDsByNameFunc: func(ctx context.Context, name string) ([]int64, error) {
			if name != "Author 0" {
				t.Errorf("unexpected author name %q", name)
			}
			return []int64{3, 4}, nil
		},
		listArticlesFunc: func(ctx context.Context, p ListParams) ([]*Article, error) {
			if !reflect.DeepEqual(p.AuthorIDs, []int64{3, 4}) {
				t.Errorf("expected AuthorIDs [3 4], got %v", p.AuthorIDs)
			}
			return articles, nil
		},
	}
	svc := NewService(repo)
	res, err := svc.ListArticles(context.Background(), ListArticlesParams{Author: "Author 0"})
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if !reflect.DeepEqual(res, articles) {
		t.Errorf("expected %v, got %v", articles, res)
	}
}

func TestService_ListArticles_UnknownAuthor(t *testing.T) {
	repo := &mockRepository{
		authorIDsByNameFunc: func(ctx context.Context, name string) ([]int64, error) {
			return nil, nil
		},
	}
	svc := NewService(repo)
	res, err := svc.ListArticles(context.Background(), ListArticlesParams{Author: "nobody"})
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if len(res) != 0 {
		t.Errorf("expected empty list, got %v", res)
	}
}

func TestService_GetArticle(t *testing.T) {
	article := &Article{ID: 1, Title: "Test"}
	repo := &mockRepository{
		getArticleFunc: func(ctx context.Context, id int64) (*Article, error) {
			return article, nil
		},
	}
	svc := NewService(repo)
	res, err := svc.GetArticle(context.Background(), 1)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if !reflect.DeepEqual(res, article) {
		t.Errorf("expected %v, got %v", article, res)
	}
}

func TestService_CreateArticle(t *testing.T) {
	repo := &mockRepository{
		createArticleFunc: func(ctx context.Context, a *Article) error {
			return nil
		},
	}
	svc := NewService(repo)

	t.Run("success", func(t *testing.T) {
		err := svc.CreateArticle(context.Background(), &Article{Title: "Test", Body: "Body"})
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
	})

	t.Run("invalid title", func(t *testing.T) {
		err := svc.CreateArticle(context.Background(), &Article{Title: "", Body: "Body"})
		if err != ErrInvalidTitle {
			t.Errorf("expected ErrInvalidTitle, got %v", err)
		}
	})

	t.Run("invalid body", func(t *testing.T) {
		err := svc.CreateArticle(context.Background(), &Article{Title: "Title", Body: ""})
		if err != ErrInvalidBody {
			t.Errorf("expected ErrInvalidBody, got %v", err)
		}
	})
}

func TestService_UpdateArticle(t *testing.T) {
	repo := &mockRepository{
		updateArticleFunc: func(ctx context.Context, a *Article) error {
			return nil
		},
	}
	svc := NewService(repo)

	t.Run("success", func(t *testing.T) {
		err := svc.UpdateArticle(context.Background(), &Article{ID: 1, Title: "Test", Body: "Body"})
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
	})

	t.Run("invalid title", func(t *testing.T) {
		err := svc.UpdateArticle(context.Background(), &Article{ID: 1, Title: "", Body: "Body"})
		if err != ErrInvalidTitle {
			t.Errorf("expected ErrInvalidTitle, got %v", err)
		}
	})

	t.Run("invalid body", func(t *testing.T) {
		err := svc.UpdateArticle(context.Background(), &Article{ID: 1, Title: "Title", Body: ""})
		if err != ErrInvalidBody {
			t.Errorf("expected ErrInvalidBody, got %v", err)
		}
	})
}
