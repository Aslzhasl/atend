package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "1234"
	dbname   = "atend"
)

func main() {

	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s "+
		"password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("❌ Cannot connect to DB:", err)
	}
	defer db.Close()

	err = db.Ping()

	if err != nil {
		log.Fatal("❌ DB ping failed:", err)
	}

	fmt.Println("✅ Connected to PostgreSQL")

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	http.HandleFunc("/location", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
			return
		}

		var loc Location
		err := json.NewDecoder(r.Body).Decode(&loc)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		query := `INSERT INTO locations (latitude, longitude) VALUES ($1, $2)`
		_, err = db.Exec(query, loc.Latitude, loc.Longitude)
		if err != nil {
			http.Error(w, "Failed to save location: "+err.Error(), http.StatusInternalServerError)
			return
		}

		fmt.Printf("📍 Saved location: lat=%.6f, lon=%.6f\n", loc.Latitude, loc.Longitude)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "Location saved successfully!")
	})

	fmt.Println("🚀 Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
