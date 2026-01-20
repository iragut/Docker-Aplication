package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"travel-journal/internal/database"
	"travel-journal/internal/middleware"
	"travel-journal/internal/models"
)

func Create_waypoint(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value(middleware.User_id_key).(string)

	var waypoint models.Waypoint
	if err := json.NewDecoder(r.Body).Decode(&waypoint); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	waypoint.User_id = user_id

	query := `INSERT INTO waypoints (user_id, location, notes, images) VALUES (?, ?, ?, ?)`
	result, err := database.Get_db().Exec(query, waypoint.User_id, waypoint.Location, waypoint.Notes, waypoint.Images)
	if err != nil {
		log.Printf("Error creating waypoint: %v", err)
		http.Error(w, "Failed to create waypoint", http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	waypoint.Id = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(waypoint)
}

func Get_waypoints(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value(middleware.User_id_key).(string)

	query := `SELECT id, user_id, location, notes, images, created_at FROM waypoints WHERE user_id = ?`
	rows, err := database.Get_db().Query(query, user_id)
	if err != nil {
		log.Printf("Error fetching waypoints: %v", err)
		http.Error(w, "Failed to fetch waypoints", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	waypoints := []models.Waypoint{}
	for rows.Next() {
		var wp models.Waypoint
		if err := rows.Scan(&wp.Id, &wp.User_id, &wp.Location, &wp.Notes, &wp.Images, &wp.Created_at); err != nil {
			log.Printf("Error scanning waypoint: %v", err)
			continue
		}
		waypoints = append(waypoints, wp)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(waypoints)
}

func Delete_waypoint(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value(middleware.User_id_key).(string)
	waypoint_id := r.URL.Query().Get("id")

	if waypoint_id == "" {
		http.Error(w, "id parameter required", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM waypoints WHERE id = ? AND user_id = ?`
	result, err := database.Get_db().Exec(query, waypoint_id, user_id)
	if err != nil {
		log.Printf("Error deleting waypoint: %v", err)
		http.Error(w, "Failed to delete waypoint", http.StatusInternalServerError)
		return
	}

	rows_affected, _ := result.RowsAffected()
	if rows_affected == 0 {
		http.Error(w, "Waypoint not found or unauthorized", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Waypoint deleted successfully"})
}

func Update_waypoint(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value(middleware.User_id_key).(string)
	waypoint_id := r.URL.Query().Get("id")

	if waypoint_id == "" {
		http.Error(w, "id parameter required", http.StatusBadRequest)
		return
	}

	var waypoint models.Waypoint
	if err := json.NewDecoder(r.Body).Decode(&waypoint); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	query := `UPDATE waypoints SET location = ?, notes = ?, images = ? WHERE id = ? AND user_id = ?`
	result, err := database.Get_db().Exec(query, waypoint.Location, waypoint.Notes, waypoint.Images, waypoint_id, user_id)
	if err != nil {
		log.Printf("Error updating waypoint: %v", err)
		http.Error(w, "Failed to update waypoint", http.StatusInternalServerError)
		return
	}

	rows_affected, _ := result.RowsAffected()
	if rows_affected == 0 {
		http.Error(w, "Waypoint not found or unauthorized", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Waypoint updated successfully"})
}
