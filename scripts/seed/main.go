package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://article:article@localhost:5436/article?sslmode=disable"
	}
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Idempotency: refuse to seed twice.
	var existing int
	if err := db.QueryRow("SELECT COUNT(*) FROM articles").Scan(&existing); err != nil {
		log.Fatal(err)
	}
	if existing >= 1000000 {
		log.Printf("already seeded (%d articles), skipping", existing)
		return
	}
	if existing > 0 {
		log.Printf("warning: %d articles already present, appending", existing)
	}

	// 1. Create authors
	// We need enough authors to have some with the same name.
	// Let's create 10,000 authors. Some will share names.
	var authorIDs []int64
	names := []string{"kumparan", "budi", "arif", "siti", "dewi", "agus", "indah", "fajar"}
	for i := 0; i < 10000; i++ {
		var name string
		if i == 0 {
			name = "kumparan"
		} else {
			// Randomly pick a name from the list, with some repetition
			name = names[i%len(names)]
		}

		var id int64
		err := db.QueryRow("INSERT INTO authors (name) VALUES ($1) RETURNING id", name).Scan(&id)
		if err != nil {
			log.Fatal(err)
		}
		authorIDs = append(authorIDs, id)
	}

	// 2. Batch insert 1,000,000 articles
	// 30% for authorIDs[0] (300,000)
	// 70% for others (700,000)

	batchSize := 5000
	for i := 0; i < 1000000; i += batchSize {
		query := "INSERT INTO articles (author_id, title, body, created_at) VALUES "
		var args []interface{}

		for j := 0; j < batchSize && (i+j) < 1000000; j++ {
			n := i + j
			var authorID int64
			if n < 300000 {
				authorID = authorIDs[0]
			} else {
				authorID = authorIDs[(n%9999)+1]
			}

			lang := "English"
			if n%2 == 0 {
				lang = "Bahasa Indonesia"
			}
			// Spread created_at over ~1M minutes (~2 years) so keyset
			// pagination has realistic timestamps instead of one instant.
			title := fmt.Sprintf("Title %d in %s", n, lang)
			body := fmt.Sprintf("Body %d in %s", n%1000, lang)

			args = append(args, authorID, title, body, n)
			// created_at is set per-row: NOW() - n minutes
			query += fmt.Sprintf("($%d, $%d, $%d, NOW() - make_interval(mins => $%d))", len(args)-3, len(args)-2, len(args)-1, len(args))
			if j < batchSize-1 && (i+j+1) < 1000000 {
				query += ", "
			}
		}

		_, err := db.Exec(query, args...)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Inserted %d articles\n", i+batchSize)
	}
	fmt.Println("Seeding complete!")
}
