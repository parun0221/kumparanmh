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

	// 1. Create authors
	// We need enough authors to have some with the same name.
	// Let's create 10,000 authors. Some will share names.
	var authorIDs []int64
	for i := 0; i < 10000; i++ {
		name := fmt.Sprintf("Author %d", i%500) // Some will share names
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
		query := "INSERT INTO articles (author_id, title, body) VALUES "
		var args []interface{}

		for j := 0; j < batchSize && (i+j) < 1000000; j++ {
			var authorID int64
			if (i + j) < 300000 {
				authorID = authorIDs[0]
			} else {
				authorID = authorIDs[((i+j)%9999)+1]
			}

			title := fmt.Sprintf("Title %d in %s", i+j, map[bool]string{true: "Indonesian", false: "English"}[(i+j)%2==0])
			body := "Some content here..."

			args = append(args, authorID, title, body)
			query += fmt.Sprintf("($%d, $%d, $%d)", len(args)-2, len(args)-1, len(args))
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
