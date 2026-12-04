package article

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func newMockRepo(t *testing.T) (*Repository, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	repo := NewRepository(db)
	return repo, mock, db
}

func TestListArticles_FirstPage(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "author_id", "title", "body", "created_at", "updated_at"}).
		AddRow(1, int64(10), "Title 1", "Body 1", now, now).
		AddRow(2, int64(10), "Title 2", "Body 2", now, now)

	mock.ExpectQuery(`SELECT id, author_id, title, body, created_at, updated_at FROM articles ORDER BY created_at DESC, id DESC LIMIT \$1`).
		WithArgs(10).
		WillReturnRows(rows)

	articles, err := repo.ListArticles(context.Background(), ListParams{Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(articles) != 2 {
		t.Fatalf("expected 2 articles, got %d", len(articles))
	}
	if articles[0].ID != 1 {
		t.Errorf("expected first article ID 1, got %d", articles[0].ID)
	}
	if articles[1].Title != "Title 2" {
		t.Errorf("expected second article title 'Title 2', got %q", articles[1].Title)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestListArticles_WithPagination(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "author_id", "title", "body", "created_at", "updated_at"}).
		AddRow(3, int64(10), "Title 3", "Body 3", now, now)

	mock.ExpectQuery(`SELECT id, author_id, title, body, created_at, updated_at FROM articles WHERE \(created_at, id\) < \(\$1, \$2\) ORDER BY created_at DESC, id DESC LIMIT \$3`).
		WithArgs(now, int64(5), 10).
		WillReturnRows(rows)

	articles, err := repo.ListArticles(context.Background(), ListParams{Limit: 10, LastCreatedAt: now, LastID: 5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(articles) != 1 {
		t.Fatalf("expected 1 article, got %d", len(articles))
	}
	if articles[0].ID != 3 {
		t.Errorf("expected article ID 3, got %d", articles[0].ID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestListArticles_WithAuthorAndKeyword(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "author_id", "title", "body", "created_at", "updated_at"})

	mock.ExpectQuery(`SELECT id, author_id, title, body, created_at, updated_at FROM articles WHERE author_id IN \(\$1, \$2\) AND \(title ILIKE \$3 OR body ILIKE \$3\) ORDER BY created_at DESC, id DESC LIMIT \$4`).
		WithArgs(int64(1), int64(2), "%x%", 10).
		WillReturnRows(rows)

	_, err := repo.ListArticles(context.Background(), ListParams{Limit: 10, AuthorIDs: []int64{1, 2}, Keyword: "x"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestListArticles_InvalidLimitDefaultsTo10(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "author_id", "title", "body", "created_at", "updated_at"})

	// limit=0 should default to 10
	mock.ExpectQuery(`LIMIT \$1`).
		WithArgs(10).
		WillReturnRows(rows)

	_, err := repo.ListArticles(context.Background(), ListParams{Limit: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// limit=200 should default to 10
	mock.ExpectQuery(`LIMIT \$1`).
		WithArgs(10).
		WillReturnRows(rows)

	_, err = repo.ListArticles(context.Background(), ListParams{Limit: 200})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestListArticles_DBError(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	mock.ExpectQuery(`SELECT`).WillReturnError(sql.ErrConnDone)

	_, err := repo.ListArticles(context.Background(), ListParams{Limit: 10})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestAuthorIDsByName(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id"}).AddRow(int64(1)).AddRow(int64(2))

	mock.ExpectQuery(`SELECT id FROM authors WHERE lower\(name\) = lower\(\$1\) ORDER BY id`).
		WithArgs("Author 0").
		WillReturnRows(rows)

	ids, err := repo.AuthorIDsByName(context.Background(), "Author 0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 2 {
		t.Errorf("expected [1 2], got %v", ids)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestGetArticle_Success(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	now := time.Now()
	row := sqlmock.NewRows([]string{"id", "author_id", "title", "body", "created_at", "updated_at"}).
		AddRow(1, int64(10), "Test Title", "Test Body", now, now)

	mock.ExpectQuery(`SELECT id, author_id, title, body, created_at, updated_at FROM articles WHERE id = \$1`).
		WithArgs(int64(1)).
		WillReturnRows(row)

	article, err := repo.GetArticle(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if article.ID != 1 {
		t.Errorf("expected ID 1, got %d", article.ID)
	}
	if article.Title != "Test Title" {
		t.Errorf("expected title 'Test Title', got %q", article.Title)
	}
	if article.AuthorID != 10 {
		t.Errorf("expected author_id 10, got %d", article.AuthorID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestGetArticle_NotFound(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	mock.ExpectQuery(`SELECT id, author_id, title, body, created_at, updated_at FROM articles WHERE id = \$1`).
		WithArgs(int64(999)).
		WillReturnError(sql.ErrNoRows)

	_, err := repo.GetArticle(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !contains(err.Error(), "article not found") {
		t.Errorf("expected 'article not found' in error, got %q", err.Error())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestGetArticle_DBError(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	mock.ExpectQuery(`SELECT`).WithArgs(int64(1)).WillReturnError(sql.ErrConnDone)

	_, err := repo.GetArticle(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !contains(err.Error(), "query article") {
		t.Errorf("expected 'query article' in error, got %q", err.Error())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestCreateArticle_Success(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	now := time.Now()
	row := sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
		AddRow(int64(42), now, now)

	mock.ExpectQuery(`INSERT INTO articles \(author_id, title, body, created_at, updated_at\) VALUES \(\$1, \$2, \$3, NOW\(\), NOW\(\)\) RETURNING id, created_at, updated_at`).
		WithArgs(int64(10), "New Title", "New Body").
		WillReturnRows(row)

	a := &Article{AuthorID: 10, Title: "New Title", Body: "New Body"}
	err := repo.CreateArticle(context.Background(), a)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.ID != 42 {
		t.Errorf("expected ID 42, got %d", a.ID)
	}
	if a.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestCreateArticle_ValidationFailure(t *testing.T) {
	repo, _, db := newMockRepo(t)
	defer db.Close()

	// Empty title
	err := repo.CreateArticle(context.Background(), &Article{Title: "", Body: "body"})
	if err == nil {
		t.Fatal("expected error for empty title")
	}

	// Empty body
	err = repo.CreateArticle(context.Background(), &Article{Title: "title", Body: ""})
	if err == nil {
		t.Fatal("expected error for empty body")
	}
}

func TestCreateArticle_DBError(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	mock.ExpectQuery(`INSERT`).WillReturnError(sql.ErrConnDone)

	err := repo.CreateArticle(context.Background(), &Article{Title: "t", Body: "b"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !contains(err.Error(), "insert article") {
		t.Errorf("expected 'insert article' in error, got %q", err.Error())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUpdateArticle_Success(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	mock.ExpectExec(`UPDATE articles SET title = \$1, body = \$2, updated_at = NOW\(\) WHERE id = \$3`).
		WithArgs("Updated Title", "Updated Body", int64(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	a := &Article{ID: 1, Title: "Updated Title", Body: "Updated Body"}
	err := repo.UpdateArticle(context.Background(), a)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUpdateArticle_ValidationFailure(t *testing.T) {
	repo, _, db := newMockRepo(t)
	defer db.Close()

	err := repo.UpdateArticle(context.Background(), &Article{ID: 1, Title: "", Body: "b"})
	if err == nil {
		t.Fatal("expected error for empty title")
	}

	err = repo.UpdateArticle(context.Background(), &Article{ID: 1, Title: "t", Body: ""})
	if err == nil {
		t.Fatal("expected error for empty body")
	}
}

func TestUpdateArticle_NotFound(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	mock.ExpectExec(`UPDATE articles SET title = \$1, body = \$2, updated_at = NOW\(\) WHERE id = \$3`).
		WithArgs("Title", "Body", int64(999)).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := repo.UpdateArticle(context.Background(), &Article{ID: 999, Title: "Title", Body: "Body"})
	if err == nil {
		t.Fatal("expected error for not found")
	}
	if !contains(err.Error(), "article not found") {
		t.Errorf("expected 'article not found' in error, got %q", err.Error())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestUpdateArticle_DBError(t *testing.T) {
	repo, mock, db := newMockRepo(t)
	defer db.Close()

	mock.ExpectExec(`UPDATE`).WillReturnError(sql.ErrConnDone)

	err := repo.UpdateArticle(context.Background(), &Article{ID: 1, Title: "t", Body: "b"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !contains(err.Error(), "update article") {
		t.Errorf("expected 'update article' in error, got %q", err.Error())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
