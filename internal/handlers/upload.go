package handlers

import (
	"encoding/json"
	"net/http"
	"travel-journal/internal/middleware"
	"travel-journal/internal/services"
)

func Upload_image(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value(middleware.User_id_key).(string)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "No image file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	category := r.FormValue("category")
	if category != "waypoints" && category != "reviews" {
		category = "waypoints"
	}

	image_url, err := services.Save_image(file, header, category)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := map[string]string{
		"user_id":   user_id,
		"image_url": image_url,
		"message":   "Image uploaded successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
