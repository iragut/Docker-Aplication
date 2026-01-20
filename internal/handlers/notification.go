package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"travel-journal/internal/middleware"
	"travel-journal/internal/services"
)

func Get_notifications(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value(middleware.User_id_key).(string)

	notifications, err := services.Get_user_notifications(user_id)
	if err != nil {
		log.Printf("Error fetching notifications: %v", err)
		http.Error(w, "Failed to fetch notifications", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notifications)
}

func Mark_notification_read(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value(middleware.User_id_key).(string)
	notification_id_str := r.URL.Query().Get("id")

	if notification_id_str == "" {
		http.Error(w, "id parameter required", http.StatusBadRequest)
		return
	}

	notification_id, err := strconv.Atoi(notification_id_str)
	if err != nil {
		http.Error(w, "Invalid notification id", http.StatusBadRequest)
		return
	}

	err = services.Mark_notification_read(notification_id, user_id)
	if err != nil {
		log.Printf("Error marking notification as read: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Notification marked as read",
	})
}
