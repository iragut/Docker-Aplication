package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"travel-journal/internal/database"
	"travel-journal/internal/middleware"
)

func Follow_curator(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value(middleware.User_id_key).(string)
	curator_id := r.URL.Query().Get("curator_id")

	if curator_id == "" {
		http.Error(w, "curator_id parameter required", http.StatusBadRequest)
		return
	}

	if user_id == curator_id {
		http.Error(w, "Cannot follow yourself", http.StatusBadRequest)
		return
	}

	query := `INSERT INTO followers (user_id, curator_id) VALUES (?, ?)`
	_, err := database.Get_db().Exec(query, user_id, curator_id)
	if err != nil {
		log.Printf("Error following curator: %v", err)
		http.Error(w, "Failed to follow curator (already following?)", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message":    "Successfully followed curator",
		"curator_id": curator_id,
	})
}

func Unfollow_curator(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value(middleware.User_id_key).(string)
	curator_id := r.URL.Query().Get("curator_id")

	if curator_id == "" {
		http.Error(w, "curator_id parameter required", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM followers WHERE user_id = ? AND curator_id = ?`
	result, err := database.Get_db().Exec(query, user_id, curator_id)
	if err != nil {
		log.Printf("Error unfollowing curator: %v", err)
		http.Error(w, "Failed to unfollow curator", http.StatusInternalServerError)
		return
	}

	rows_affected, _ := result.RowsAffected()
	if rows_affected == 0 {
		http.Error(w, "Not following this curator", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Successfully unfollowed curator",
	})
}

func Get_my_following(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value(middleware.User_id_key).(string)

	query := `SELECT curator_id, created_at FROM followers WHERE user_id = ? ORDER BY created_at DESC`
	rows, err := database.Get_db().Query(query, user_id)
	if err != nil {
		log.Printf("Error fetching following list: %v", err)
		http.Error(w, "Failed to fetch following list", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Following struct {
		Curator_id string `json:"curator_id"`
		Created_at string `json:"created_at"`
	}

	following := []Following{}
	for rows.Next() {
		var f Following
		if err := rows.Scan(&f.Curator_id, &f.Created_at); err != nil {
			log.Printf("Error scanning following: %v", err)
			continue
		}
		following = append(following, f)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(following)
}

func Get_curator_followers(w http.ResponseWriter, r *http.Request) {
	curator_id := r.URL.Query().Get("curator_id")

	if curator_id == "" {
		http.Error(w, "curator_id parameter required", http.StatusBadRequest)
		return
	}

	query := `SELECT COUNT(*) FROM followers WHERE curator_id = ?`
	var count int
	err := database.Get_db().QueryRow(query, curator_id).Scan(&count)
	if err != nil {
		log.Printf("Error counting followers: %v", err)
		http.Error(w, "Failed to count followers", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"curator_id":     curator_id,
		"follower_count": count,
	})
}
