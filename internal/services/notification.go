package services

import (
	"fmt"
	"log"
	"travel-journal/internal/database"
	"travel-journal/internal/models"
)

type Notification_event struct {
	Curator_id  string
	Review_id   int
	Location_id string
}

var notification_channel chan Notification_event

func Init_notification_service() {
	notification_channel = make(chan Notification_event, 100)

	// Start notification worker goroutine
	go notification_worker()

	log.Println("Notification service started")
}

func notification_worker() {
	for event := range notification_channel {
		process_notification(event)
	}
}

func Send_notification(curator_id string, review_id int, location_id string) {
	event := Notification_event{
		Curator_id:  curator_id,
		Review_id:   review_id,
		Location_id: location_id,
	}

	select {
	case notification_channel <- event:
		log.Printf("Notification queued for curator %s, review %d", curator_id, review_id)
	default:
		log.Printf("Warning: Notification queue full, dropping notification")
	}
}

func process_notification(event Notification_event) {
	query := `SELECT user_id FROM followers WHERE curator_id = ?`
	rows, err := database.Get_db().Query(query, event.Curator_id)
	if err != nil {
		log.Printf("Error fetching followers: %v", err)
		return
	}
	defer rows.Close()

	var follower_ids []string
	for rows.Next() {
		var user_id string
		if err := rows.Scan(&user_id); err != nil {
			log.Printf("Error scanning follower: %v", err)
			continue
		}
		follower_ids = append(follower_ids, user_id)
	}

	if len(follower_ids) == 0 {
		log.Printf("No followers to notify for curator %s", event.Curator_id)
		return
	}

	// Create notifications for each follower
	message := fmt.Sprintf("New review posted at %s", event.Location_id)

	for _, follower_id := range follower_ids {
		insert_query := `INSERT INTO notifications (user_id, curator_id, review_id, message) VALUES (?, ?, ?, ?)`
		_, err := database.Get_db().Exec(insert_query, follower_id, event.Curator_id, event.Review_id, message)
		if err != nil {
			log.Printf("Error creating notification for user %s: %v", follower_id, err)
			continue
		}
		log.Printf("Notification sent to user %s", follower_id)
	}

	log.Printf("Processed notifications for %d followers", len(follower_ids))
}

func Get_user_notifications(user_id string) ([]models.Notification, error) {
	query := `SELECT id, user_id, curator_id, review_id, message, is_read, created_at 
			  FROM notifications 
			  WHERE user_id = ? 
			  ORDER BY created_at DESC`

	rows, err := database.Get_db().Query(query, user_id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []models.Notification
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.Id, &n.User_id, &n.Curator_id, &n.Review_id, &n.Message, &n.Is_read, &n.Created_at); err != nil {
			log.Printf("Error scanning notification: %v", err)
			continue
		}
		notifications = append(notifications, n)
	}

	return notifications, nil
}

func Mark_notification_read(notification_id int, user_id string) error {
	query := `UPDATE notifications SET is_read = TRUE WHERE id = ? AND user_id = ?`
	result, err := database.Get_db().Exec(query, notification_id, user_id)
	if err != nil {
		return err
	}

	rows_affected, _ := result.RowsAffected()
	if rows_affected == 0 {
		return fmt.Errorf("notification not found or unauthorized")
	}

	return nil
}
