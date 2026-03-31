package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

type BookingRequest struct {
	EventID int `json:"event_id"`
	UserID  int `json:"user_id"`
}

type Booking struct {
	ID      int    `json:"id"`
	EventID int    `json:"event_id"`
	UserID  int    `json:"user_id"`
	Status  string `json:"status"`
}

var bookings = []Booking{}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	eventServiceURL := os.Getenv("EVENT_SERVICE_URL")

	http.HandleFunc("/bookings", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			var req BookingRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			// 1. Check Event Availability (Mock call to Event Service)
			// In a real app, we would GET /events/:id and check tickets.
			// For this demo, we'll just log it.
			log.Printf("Checking availability for event %d", req.EventID)
			if eventServiceURL != "" {
				// Simple check to ensure service is reachable
				resp, err := http.Get(fmt.Sprintf("%s/events", eventServiceURL))
				if err != nil {
					log.Printf("Failed to call event service: %v", err)
					http.Error(w, "Event service unavailable", http.StatusServiceUnavailable)
					return
				}
				defer resp.Body.Close()
			}

			// 2. Create Booking
			newBooking := Booking{
				ID:      len(bookings) + 1,
				EventID: req.EventID,
				UserID:  req.UserID,
				Status:  "CONFIRMED",
			}
			bookings = append(bookings, newBooking)

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(newBooking)
			return
		}

		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(bookings)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	log.Printf("Booking Service running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
