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

func (m *mockRepo) ListArticles(ctx context.Context, p ListParams) ([]*Article, error) {
	return m.articles, nil
}
func (m *mockRepo) AuthorIDsByName(ctx context.Context, name string) ([]int64, error) {
	return []int64{10}, nil
}
func (m *mockRepo) GetArticle(ctx context.Context, id int64) (*Article, error) { return nil, nil }
func (m *mockRepo) CreateArticle(ctx context.Context, a *Article) error { return nil }
func (m *mockRepo) UpdateArticle(ctx context.Context, a *Article) error { return nil }

func TestHandler_ListArticles(t *testing.T) {
	now := time.Now()
	repo := &mockRepo{
		articles: []*Article{
			{ID: 1, Title: "Test Article", CreatedAt: now},
		},
	}
	svc := NewService(repo)
	h := NewHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/articles?limit=5&author=x&q=y", nil)
	w := httptest.NewRecorder()

	h.ListArticles(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status OK, got %d", w.Code)
	}

	var resp ArticleListResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Articles) != 1 {
		t.Errorf("expected 1 article, got %d", len(resp.Articles))
	}
	// Short page (1 < limit 5): no next cursor.
	if resp.NextCursor != "" {
		t.Errorf("expected no next cursor, got %q", resp.NextCursor)
	}
}

func TestHandler_CursorRoundTrip(t *testing.T) {
	ts, id := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), int64(42)
	got, gotID, err := decodeCursor(encodeCursor(&Article{CreatedAt: ts, ID: id}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Equal(ts) || gotID != id {
		t.Errorf("round trip mismatch: %v %d vs %v %d", got, gotID, ts, id)
	}

	if _, _, err := decodeCursor("!!!not-base64!!!"); err == nil {
		t.Error("expected error for invalid cursor")
	}
}
