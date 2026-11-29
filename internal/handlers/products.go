package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type product struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       string    `json:"price"`
	City        string    `json:"city"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func ListProducts(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`SELECT id, title, description, price, city, status, created_at
			FROM products
			ORDER BY created_at DESC
			LIMIT 10
			OFFSET 0`)
		if err != nil {
			log.Printf("ListProducts db.Query: %v", err)
			http.Error(w, "Failed to query products.", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		products := []product{}
		for rows.Next() {
			var p product
			if err := rows.Scan(&p.ID, &p.Title, &p.Description, &p.Price, &p.City, &p.Status, &p.CreatedAt); err != nil {
				log.Printf("ListProducts rows.Scan: %v", err)
				http.Error(w, "Failed to scan product rows.", http.StatusInternalServerError)
				return
			}
			products = append(products, p)
		}

		if err := rows.Err(); err != nil {
			log.Printf("ListProducts rows.Err: %v", err)
			http.Error(w, "Failed to scan product rows.", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(products)
	}
}
