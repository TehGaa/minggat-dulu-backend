package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"minggat-dulu-backend/internal/booking/model"
	"minggat-dulu-backend/internal/booking/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	bookingCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	bookingCodeLength   = 6
	defaultCurrency     = "IDR"
)

type BookingService interface {
	CreateBooking(ctx context.Context, req model.CreateBookingRequest) (*model.Booking, error)
	GetBookingByID(ctx context.Context, bookingID string) (*model.Booking, error)
	GetBookingsByUserID(ctx context.Context, userID, catalogType string) ([]model.Booking, error)
	DeleteBooking(ctx context.Context, bookingID string) error
}

type bookingServiceImpl struct {
	bookingRepository repository.BookingRepository
}

func NewBookingService(bookingRepository repository.BookingRepository) BookingService {
	return &bookingServiceImpl{
		bookingRepository: bookingRepository,
	}
}

func (s *bookingServiceImpl) CreateBooking(ctx context.Context, req model.CreateBookingRequest) (*model.Booking, error) {
	userOID, err := bson.ObjectIDFromHex(strings.TrimSpace(req.UserID))
	if err != nil {
		return nil, fmt.Errorf("%w: user_id must be a valid ObjectID", model.ErrInvalidBooking)
	}

	catalogType := strings.ToLower(strings.TrimSpace(req.CatalogType))
	if catalogType == "" {
		return nil, fmt.Errorf("%w: catalog_type is required (e.g. flight, hotel, train)", model.ErrInvalidBooking)
	}

	itemID := strings.TrimSpace(req.ItemID)
	if itemID == "" {
		return nil, fmt.Errorf("%w: item_id is required", model.ErrInvalidBooking)
	}

	if len(req.Travelers) == 0 {
		return nil, fmt.Errorf("%w: at least one traveler is required", model.ErrInvalidBooking)
	}

	travelers := make([]model.Traveler, 0, len(req.Travelers))
	for i, t := range req.Travelers {
		fullName := strings.TrimSpace(t.FullName)
		if fullName == "" {
			return nil, fmt.Errorf("%w: traveler %d full_name is required", model.ErrInvalidBooking, i+1)
		}
		travelers = append(travelers, model.Traveler{
			FullName: fullName,
			Email:    strings.TrimSpace(t.Email),
			Phone:    strings.TrimSpace(t.Phone),
			IDNumber: strings.TrimSpace(t.IDNumber),
		})
	}

	quantity := req.Quantity
	if quantity <= 0 {
		quantity = len(travelers)
	}

	totalPrice := req.TotalPrice
	if totalPrice <= 0 && req.UnitPrice > 0 {
		totalPrice = req.UnitPrice * int64(quantity)
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = defaultCurrency
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = model.BookingStatusConfirmed
	}

	bookingCode, err := generateBookingCode()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	booking := &model.Booking{
		BookingCode:  bookingCode,
		UserID:       userOID,
		CatalogType:  catalogType,
		ItemID:       itemID,
		HoldID:       strings.TrimSpace(req.HoldID),
		Quantity:     quantity,
		UnitPrice:    req.UnitPrice,
		TotalPrice:   totalPrice,
		Currency:     currency,
		Travelers:    travelers,
		ItemSnapshot: req.ItemSnapshot,
		Status:       status,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	return s.bookingRepository.CreateBooking(ctx, booking)
}

func (s *bookingServiceImpl) GetBookingByID(ctx context.Context, bookingID string) (*model.Booking, error) {
	bookingID = strings.TrimSpace(bookingID)
	if bookingID == "" {
		return nil, model.ErrInvalidID
	}
	return s.bookingRepository.GetBookingByID(ctx, bookingID)
}

func (s *bookingServiceImpl) GetBookingsByUserID(ctx context.Context, userID, catalogType string) ([]model.Booking, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, model.ErrInvalidID
	}
	return s.bookingRepository.GetBookingsByUserID(ctx, userID, catalogType)
}

func (s *bookingServiceImpl) DeleteBooking(ctx context.Context, bookingID string) error {
	bookingID = strings.TrimSpace(bookingID)
	if bookingID == "" {
		return model.ErrInvalidID
	}
	return s.bookingRepository.DeleteBooking(ctx, bookingID)
}

func generateBookingCode() (string, error) {
	max := big.NewInt(int64(len(bookingCodeAlphabet)))
	buf := make([]byte, bookingCodeLength)
	for i := range buf {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		buf[i] = bookingCodeAlphabet[n.Int64()]
	}
	return "MD-" + string(buf), nil
}
