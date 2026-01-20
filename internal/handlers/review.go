package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"travel-journal/internal/database"
	"travel-journal/internal/middleware"
	"travel-journal/internal/models"
	"travel-journal/internal/services"
)

func Create_review(w http.ResponseWriter, r *http.Request) {
	curator_id := r.Context().Value(middleware.User_id_key).(string)

	var review models.Review
	if err := json.NewDecoder(r.Body).Decode(&review); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	review.Curator_id = curator_id

	query := `INSERT INTO reviews (curator_id, location_id, content, rating, images) VALUES (?, ?, ?, ?, ?)`
	result, err := database.Get_db().Exec(query, review.Curator_id, review.Location_id, review.Content, review.Rating, review.Images)
	if err != nil {
		log.Printf("Error creating review: %v", err)
		http.Error(w, "Failed to create review", http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	review.Id = int(id)

	// Send notifications to followers asynchronously
	go services.Send_notification(curator_id, review.Id, review.Location_id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(review)
}

func Get_reviews(w http.ResponseWriter, r *http.Request) {
	location_id := r.URL.Query().Get("location_id")
	if location_id == "" {
		http.Error(w, "location_id parameter required", http.StatusBadRequest)
		return
	}

	query := `SELECT id, curator_id, location_id, content, rating, images, created_at FROM reviews WHERE location_id = ?`
	rows, err := database.Get_db().Query(query, location_id)
	if err != nil {
		log.Printf("Error fetching reviews: %v", err)
		http.Error(w, "Failed to fetch reviews", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	reviews := []models.Review{}
	for rows.Next() {
		var rev models.Review
		if err := rows.Scan(&rev.Id, &rev.Curator_id, &rev.Location_id, &rev.Content, &rev.Rating, &rev.Images, &rev.Created_at); err != nil {
			log.Printf("Error scanning review: %v", err)
			continue
		}
		reviews = append(reviews, rev)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reviews)
}

func Get_all_reviews(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, curator_id, location_id, content, rating, images, created_at FROM reviews ORDER BY created_at DESC`
	rows, err := database.Get_db().Query(query)
	if err != nil {
		log.Printf("Error fetching all reviews: %v", err)
		http.Error(w, "Failed to fetch reviews", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	reviews := []models.Review{}
	for rows.Next() {
		var rev models.Review
		if err := rows.Scan(&rev.Id, &rev.Curator_id, &rev.Location_id, &rev.Content, &rev.Rating, &rev.Images, &rev.Created_at); err != nil {
			log.Printf("Error scanning review: %v", err)
			continue
		}
		reviews = append(reviews, rev)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reviews)
}
