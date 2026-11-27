package model

import (
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	BookingStatusConfirmed = "confirmed"
	BookingStatusPending   = "pending_payment"
	BookingStatusCancelled = "cancelled"
)

var (
	ErrBookingNotFound = errors.New("booking not found")
	ErrInvalidBooking  = errors.New("invalid booking payload")
	ErrInvalidID       = errors.New("invalid id")
)

type Traveler struct {
	FullName string `bson:"full_name" json:"full_name"`
	Email    string `bson:"email,omitempty" json:"email,omitempty"`
	Phone    string `bson:"phone,omitempty" json:"phone,omitempty"`
	IDNumber string `bson:"id_number,omitempty" json:"id_number,omitempty"`
}

type Booking struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	BookingCode  string        `bson:"booking_code" json:"booking_code"`
	UserID       bson.ObjectID `bson:"user_id" json:"user_id"`
	CatalogType  string        `bson:"catalog_type" json:"catalog_type"`
	ItemID       string        `bson:"item_id" json:"item_id"`
	HoldID       string        `bson:"hold_id,omitempty" json:"hold_id,omitempty"`
	Quantity     int           `bson:"quantity" json:"quantity"`
	UnitPrice    int64         `bson:"unit_price" json:"unit_price"`
	TotalPrice   int64         `bson:"total_price" json:"total_price"`
	Currency     string        `bson:"currency" json:"currency"`
	Travelers    []Traveler    `bson:"travelers" json:"travelers"`
	ItemSnapshot bson.M        `bson:"item_snapshot,omitempty" json:"item_snapshot,omitempty"`
	Status       string        `bson:"status" json:"status"`
	CreatedAt    time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time     `bson:"updated_at" json:"updated_at"`
}

type CreateBookingRequest struct {
	UserID       string     `json:"user_id"`
	CatalogType  string     `json:"catalog_type"`
	ItemID       string     `json:"item_id"`
	HoldID       string     `json:"hold_id,omitempty"`
	Quantity     int        `json:"quantity,omitempty"`
	UnitPrice    int64      `json:"unit_price"`
	TotalPrice   int64      `json:"total_price,omitempty"`
	Currency     string     `json:"currency,omitempty"`
	Travelers    []Traveler `json:"travelers"`
	ItemSnapshot bson.M     `json:"item_snapshot,omitempty"`
	Status       string     `json:"status,omitempty"`
}
