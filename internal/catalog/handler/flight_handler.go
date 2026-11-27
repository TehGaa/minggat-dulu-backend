package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"minggat-dulu-backend/internal/catalog/model"
	"minggat-dulu-backend/internal/catalog/service"

	"github.com/go-chi/chi/v5"
)

type FlightHandler struct {
	flightService service.FlightService
}

func NewFlightHandler(flightService service.FlightService) *FlightHandler {
	return &FlightHandler{
		flightService: flightService,
	}
}

func (h *FlightHandler) CreateFlight(w http.ResponseWriter, r *http.Request) {
	var req model.CreateFlightRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	flight, err := h.flightService.CreateFlight(r.Context(), req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, flight)
}

func (h *FlightHandler) GetFlightByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	flight, err := h.flightService.GetFlightByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, flight)
}

func (h *FlightHandler) UpdateFlight(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req model.UpdateFlightRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	flight, err := h.flightService.UpdateFlight(r.Context(), id, req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, flight)
}

func (h *FlightHandler) DeleteFlight(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.flightService.DeleteFlight(r.Context(), id); err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "flight deleted"})
}

func (h *FlightHandler) SearchFlights(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	query := model.SearchFlightsQuery{
		Origin:        q.Get("origin"),
		Destination:   q.Get("destination"),
		DepartureDate: q.Get("date"),
		CabinClass:    q.Get("cabin_class"),
		AirlineCode:   q.Get("airline"),
		SortBy:        q.Get("sort"),
	}

	if rawPassengers := q.Get("passengers"); rawPassengers != "" {
		passengers, err := strconv.Atoi(rawPassengers)
		if err != nil {
			writeError(w, http.StatusBadRequest, "passengers must be an integer")
			return
		}
		query.Passengers = passengers
	}

	if rawMaxPrice := q.Get("max_price"); rawMaxPrice != "" {
		maxPrice, err := strconv.ParseInt(rawMaxPrice, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "max_price must be an integer")
			return
		}
		query.MaxPrice = maxPrice
	}

	if rawPage := q.Get("page"); rawPage != "" {
		page, err := strconv.Atoi(rawPage)
		if err != nil {
			writeError(w, http.StatusBadRequest, "page must be an integer")
			return
		}
		query.Page = page
	}

	if rawLimit := q.Get("limit"); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil {
			writeError(w, http.StatusBadRequest, "limit must be an integer")
			return
		}
		query.Limit = limit
	}

	res, err := h.flightService.SearchFlights(r.Context(), query)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *FlightHandler) ListActiveRoutes(w http.ResponseWriter, r *http.Request) {
	routes, err := h.flightService.ListActiveRoutes(r.Context())
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"routes": routes})
}

func (h *FlightHandler) HoldSeats(w http.ResponseWriter, r *http.Request) {
	flightID := chi.URLParam(r, "id")

	var req model.SeatHoldRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	hold, err := h.flightService.HoldSeats(r.Context(), flightID, req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, hold)
}

func (h *FlightHandler) ConfirmSeatHold(w http.ResponseWriter, r *http.Request) {
	holdID := chi.URLParam(r, "holdId")

	hold, err := h.flightService.ConfirmSeatHold(r.Context(), holdID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "seat hold confirmed",
		"hold":    hold,
	})
}

func (h *FlightHandler) ReleaseSeatHold(w http.ResponseWriter, r *http.Request) {
	holdID := chi.URLParam(r, "holdId")

	hold, err := h.flightService.ReleaseSeatHold(r.Context(), holdID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "seat hold released",
		"hold":    hold,
	})
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrInvalidFlight),
		errors.Is(err, model.ErrInvalidCabinClass),
		errors.Is(err, model.ErrInvalidID):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, model.ErrFlightNotFound),
		errors.Is(err, model.ErrHoldNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, model.ErrInsufficientSeats):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
