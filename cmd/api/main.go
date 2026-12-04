package main

import (
	"log"
	"net/http"

	"github.com/parun0221/articlekmh/internal/article"
	"github.com/parun0221/articlekmh/internal/config"
	"github.com/parun0221/articlekmh/internal/platform/database"
)

func main() {
	cfg := config.LoadDBConfig()

	db, err := database.New(cfg.URL, cfg.PoolMax)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}

	repo := article.NewRepository(db)
	svc := article.NewService(repo)
	h := article.NewHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	if h != nil {
		mux.HandleFunc("GET /articles", h.ListArticles)
		mux.HandleFunc("GET /articles/get", h.GetArticle)
		mux.HandleFunc("POST /articles", h.CreateArticle)
		mux.HandleFunc("PUT /articles/update", h.UpdateArticle)
	}

	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
