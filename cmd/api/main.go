package main

import (
	"log"
	"net/http"
	"travel-journal/config"
	"travel-journal/internal/database"
	"travel-journal/internal/handlers"
	"travel-journal/internal/middleware"
	"travel-journal/internal/services"

	"github.com/gorilla/mux"
)

func main() {
	cfg := config.Load()

	err := database.Connect(
		cfg.Db_host,
		cfg.Db_port,
		cfg.Db_user,
		cfg.Db_password,
		cfg.Db_name,
	)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	middleware.Init_auth(cfg.Keycloak_url, cfg.Keycloak_realm)

	err = middleware.Init_rate_limiter(
		cfg.Redis_host,
		cfg.Redis_port,
		cfg.Redis_password,
		cfg.Rate_limit_requests,
		cfg.Rate_limit_window,
	)
	if err != nil {
		log.Fatal("Failed to initialize rate limiter:", err)
	}

	services.Init_notification_service()

	err = services.Init_upload_service(cfg.Upload_dir, cfg.Max_upload_size, cfg.Allowed_extensions)
	if err != nil {
		log.Fatal("Failed to initialize upload service:", err)
	}

	router := mux.NewRouter()

	// Apply rate limiting to all routes
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			middleware.Rate_limit_middleware(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r)
			})(w, r)
		})
	})

	// Waypoint routes (authenticated)
	router.HandleFunc("/waypoints", middleware.Auth_middleware(handlers.Get_waypoints)).Methods("GET")
	router.HandleFunc("/waypoint", middleware.Auth_middleware(handlers.Create_waypoint)).Methods("POST")
	router.HandleFunc("/waypoint", middleware.Auth_middleware(handlers.Update_waypoint)).Methods("PUT")
	router.HandleFunc("/waypoint", middleware.Auth_middleware(handlers.Delete_waypoint)).Methods("DELETE")

	// Review routes
	router.HandleFunc("/reviews", handlers.Get_reviews).Methods("GET")
	router.HandleFunc("/reviews/all", handlers.Get_all_reviews).Methods("GET")
	router.HandleFunc("/reviews", middleware.Require_role("curator", handlers.Create_review)).Methods("POST")

	// Follow routes (authenticated)
	router.HandleFunc("/follow", middleware.Auth_middleware(handlers.Follow_curator)).Methods("POST")
	router.HandleFunc("/unfollow", middleware.Auth_middleware(handlers.Unfollow_curator)).Methods("DELETE")
	router.HandleFunc("/following", middleware.Auth_middleware(handlers.Get_my_following)).Methods("GET")
	router.HandleFunc("/followers", handlers.Get_curator_followers).Methods("GET")

	// Notification routes (authenticated)
	router.HandleFunc("/notifications", middleware.Auth_middleware(handlers.Get_notifications)).Methods("GET")
	router.HandleFunc("/notifications/read", middleware.Auth_middleware(handlers.Mark_notification_read)).Methods("PUT")

	// Upload routes (authenticated)
	router.HandleFunc("/upload", middleware.Auth_middleware(handlers.Upload_image)).Methods("POST")

	// Static file serving for uploaded images
	router.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	log.Printf("Server starting on port %s", cfg.App_port)
	log.Fatal(http.ListenAndServe(":"+cfg.App_port, router))
}
