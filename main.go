/*
package is like a namespce in c#
and import is using

fmt is like a Console class

struct is like a class itself
*/

// main package is the entry point of the application
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
)

var dbConn *pgx.Conn

func main() {
	connStr := "postgres://postgres:supersecretpassword@localhost:5432/taskflow"

	// Connect to the PostgreSQL database
	var err error
	dbConn, err = pgx.Connect(context.Background(), connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer dbConn.Close(context.Background())

	fmt.Println("Successfully connected to PostgreSQL database!")

	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var testNum int
		err := dbConn.QueryRow(context.Background(), "SELECT 1").Scan(&testNum)

		status := map[string]string{
			"status":   "healthy",
			"database": "connected to postgres",
		}

		if err != nil {
			status["database"] = "connection failed"
		}

		json.NewEncoder(w).Encode(status)
	})

	fmt.Println("Server starting on port 8080...")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
	}
}
