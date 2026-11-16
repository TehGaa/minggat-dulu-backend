package handler

import (
	"encoding/json"
	"minggat-dulu-backend/internal/booking/service"
	"net/http"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type BookingHandler struct {
	bookingService service.BookingService
}

func NewBookingHandler(bookingService service.BookingService) *BookingHandler {
	return &BookingHandler{
		bookingService: bookingService,
	}
}

func (h *BookingHandler) GetBookingsByUserId(w http.ResponseWriter, r *http.Request) {
	var body bson.M
	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userId, ok := body["userId"].(string)
	if !ok || userId == "" {
		http.Error(w, "userId is required and must be a string", http.StatusBadRequest)
		return
	}

	bookings, err := h.bookingService.GetUserBokingsByUserId(r.Context(), userId)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(bookings)
}

func (h *BookingHandler) CreateBookingsByUserId(w http.ResponseWriter, r *http.Request) {
	var body bson.M
	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userId, ok := body["userId"].(string)
	if !ok || userId == "" {
		http.Error(w, "userId is required and must be a string", http.StatusBadRequest)
		return
	}

	rawBookings, ok := body["bookings"].([]bson.M)
	if !ok || len(rawBookings) == 0 {
		http.Error(w, "bookings is required and must be not empty", http.StatusBadRequest)
		return
	}

	bookings, err := h.bookingService.CreateBookingsByUserId(r.Context(), userId, rawBookings)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(bookings)
}
