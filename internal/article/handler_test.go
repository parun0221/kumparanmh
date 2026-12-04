package article

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type mockRepo struct {
	articles []*Article
}

func (m *mockRepo) ListArticles(ctx context.Context, limit int, lastCreatedAt time.Time, lastID int64) ([]*Article, error) {
	return m.articles, nil
}
func (m *mockRepo) GetArticle(ctx context.Context, id int64) (*Article, error) { return nil, nil }
func (m *mockRepo) CreateArticle(ctx context.Context, a *Article) error { return nil }
func (m *mockRepo) UpdateArticle(ctx context.Context, a *Article) error { return nil }

func TestHandler_ListArticles(t *testing.T) {
	repo := &mockRepo{
		articles: []*Article{
			{ID: 1, Title: "Test Article"},
		},
	}
	svc := NewService(repo)
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/articles", nil)
	w := httptest.NewRecorder()

	h.ListArticles(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", w.Code)
	}

	var articles []*Article
	if err := json.NewDecoder(w.Body).Decode(&articles); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(articles) != 1 {
		t.Errorf("expected 1 article, got %d", len(articles))
	}
}
