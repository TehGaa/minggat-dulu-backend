package model

import (
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	CabinEconomy        = "economy"
	CabinPremiumEconomy = "premium_economy"
	CabinBusiness       = "business"
	CabinFirst          = "first"
)

const (
	FlightStatusScheduled = "scheduled"
	FlightStatusDelayed   = "delayed"
	FlightStatusCancelled = "cancelled"
	FlightStatusDeparted  = "departed"
)

var (
	ErrFlightNotFound    = errors.New("flight not found")
	ErrInsufficientSeats = errors.New("insufficient available seats")
	ErrHoldNotFound      = errors.New("seat hold not found or expired")
	ErrInvalidFlight     = errors.New("invalid flight payload")
	ErrInvalidCabinClass = errors.New("invalid cabin class")
	ErrInvalidID         = errors.New("invalid flight id")
)

func IsValidCabinClass(cabin string) bool {
	switch strings.ToLower(strings.TrimSpace(cabin)) {
	case CabinEconomy, CabinPremiumEconomy, CabinBusiness, CabinFirst:
		return true
	default:
		return false
	}
}

func IsValidFlightStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case FlightStatusScheduled, FlightStatusDelayed, FlightStatusCancelled, FlightStatusDeparted:
		return true
	default:
		return false
	}
}

type Airport struct {
	Code     string `bson:"code" json:"code"`
	Name     string `bson:"name" json:"name"`
	City     string `bson:"city" json:"city"`
	Country  string `bson:"country" json:"country"`
	Terminal string `bson:"terminal,omitempty" json:"terminal,omitempty"`
}

type Airline struct {
	Code    string `bson:"code" json:"code"`
	Name    string `bson:"name" json:"name"`
	LogoURL string `bson:"logo_url,omitempty" json:"logo_url,omitempty"`
}

type CabinFare struct {
	CabinClass     string `bson:"cabin_class" json:"cabin_class"`
	Price          int64  `bson:"price" json:"price"`
	Currency       string `bson:"currency" json:"currency"`
	TotalSeats     int    `bson:"total_seats" json:"total_seats"`
	AvailableSeats int    `bson:"available_seats" json:"available_seats"`
	BaggageKg      int    `bson:"baggage_kg" json:"baggage_kg"`
	CabinBaggageKg int    `bson:"cabin_baggage_kg" json:"cabin_baggage_kg"`
	Refundable     bool   `bson:"refundable" json:"refundable"`
	Reschedulable  bool   `bson:"reschedulable" json:"reschedulable"`
}

type Flight struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	FlightNumber    string        `bson:"flight_number" json:"flight_number"`
	Airline         Airline       `bson:"airline" json:"airline"`
	Origin          Airport       `bson:"origin" json:"origin"`
	Destination     Airport       `bson:"destination" json:"destination"`
	DepartureTime   time.Time     `bson:"departure_time" json:"departure_time"`
	ArrivalTime     time.Time     `bson:"arrival_time" json:"arrival_time"`
	DurationMinutes int           `bson:"duration_minutes" json:"duration_minutes"`
	Aircraft        string        `bson:"aircraft,omitempty" json:"aircraft,omitempty"`
	Status          string        `bson:"status" json:"status"`
	Fares           []CabinFare   `bson:"fares" json:"fares"`
	CreatedAt       time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time     `bson:"updated_at" json:"updated_at"`
}

type Route struct {
	Origin      Airport `bson:"origin" json:"origin"`
	Destination Airport `bson:"destination" json:"destination"`
	FlightCount int64   `bson:"flight_count" json:"flight_count"`
}

type CreateFlightRequest struct {
	FlightNumber  string      `json:"flight_number"`
	Airline       Airline     `json:"airline"`
	Origin        Airport     `json:"origin"`
	Destination   Airport     `json:"destination"`
	DepartureTime time.Time   `json:"departure_time"`
	ArrivalTime   time.Time   `json:"arrival_time"`
	Aircraft      string      `json:"aircraft,omitempty"`
	Status        string      `json:"status,omitempty"`
	Fares         []CabinFare `json:"fares"`
}

type UpdateFlightRequest struct {
	DepartureTime *time.Time  `json:"departure_time,omitempty"`
	ArrivalTime   *time.Time  `json:"arrival_time,omitempty"`
	Aircraft      *string     `json:"aircraft,omitempty"`
	Status        *string     `json:"status,omitempty"`
	Fares         []CabinFare `json:"fares,omitempty"`
}

type SearchFlightsQuery struct {
	Origin        string
	Destination   string
	DepartureDate string // YYYY-MM-DD (UTC)
	CabinClass    string
	Passengers    int
	AirlineCode   string
	MaxPrice      int64
	SortBy        string // departure_asc, duration_asc, price_asc, price_desc
	Page          int
	Limit         int
}

type SearchFlightsResponse struct {
	Flights []Flight `json:"flights"`
	Total   int64    `json:"total"`
	Page    int      `json:"page"`
	Limit   int      `json:"limit"`
}

type SeatHoldRequest struct {
	CabinClass string `json:"cabin_class"`
	Seats      int    `json:"seats"`
	TTLMinutes int    `json:"ttl_minutes,omitempty"`
}

type SeatHold struct {
	HoldID     string    `json:"hold_id"`
	FlightID   string    `json:"flight_id"`
	CabinClass string    `json:"cabin_class"`
	Seats      int       `json:"seats"`
	UnitPrice  int64     `json:"unit_price"`
	TotalPrice int64     `json:"total_price"`
	Currency   string    `json:"currency"`
	ExpiresAt  time.Time `json:"expires_at"`
}
