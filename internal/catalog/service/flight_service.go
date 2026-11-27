package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"minggat-dulu-backend/internal/catalog/model"
	"minggat-dulu-backend/internal/catalog/repository"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	defaultHoldTTLMinutes = 15
	maxHoldTTLMinutes     = 60
	maxSeatsPerHold       = 9
	defaultCurrency       = "IDR"
)

type FlightService interface {
	CreateFlight(ctx context.Context, req model.CreateFlightRequest) (*model.Flight, error)
	GetFlightByID(ctx context.Context, id string) (*model.Flight, error)
	UpdateFlight(ctx context.Context, id string, req model.UpdateFlightRequest) (*model.Flight, error)
	DeleteFlight(ctx context.Context, id string) error
	SearchFlights(ctx context.Context, query model.SearchFlightsQuery) (*model.SearchFlightsResponse, error)
	ListActiveRoutes(ctx context.Context) ([]model.Route, error)
	HoldSeats(ctx context.Context, flightID string, req model.SeatHoldRequest) (*model.SeatHold, error)
	ConfirmSeatHold(ctx context.Context, holdID string) (*model.SeatHold, error)
	ReleaseSeatHold(ctx context.Context, holdID string) (*model.SeatHold, error)
}

type flightServiceImpl struct {
	flightRepository repository.FlightRepository
}

func NewFlightService(flightRepository repository.FlightRepository) FlightService {
	return &flightServiceImpl{
		flightRepository: flightRepository,
	}
}

func (s *flightServiceImpl) CreateFlight(ctx context.Context, req model.CreateFlightRequest) (*model.Flight, error) {
	flightNumber := strings.ToUpper(strings.TrimSpace(req.FlightNumber))
	if flightNumber == "" {
		return nil, fmt.Errorf("%w: flight_number is required", model.ErrInvalidFlight)
	}

	airline := model.Airline{
		Code:    strings.ToUpper(strings.TrimSpace(req.Airline.Code)),
		Name:    strings.TrimSpace(req.Airline.Name),
		LogoURL: strings.TrimSpace(req.Airline.LogoURL),
	}
	if airline.Code == "" || airline.Name == "" {
		return nil, fmt.Errorf("%w: airline code and name are required", model.ErrInvalidFlight)
	}

	origin := normalizeAirport(req.Origin)
	destination := normalizeAirport(req.Destination)
	if len(origin.Code) != 3 || origin.Name == "" {
		return nil, fmt.Errorf("%w: origin must include a 3-letter IATA code and name", model.ErrInvalidFlight)
	}
	if len(destination.Code) != 3 || destination.Name == "" {
		return nil, fmt.Errorf("%w: destination must include a 3-letter IATA code and name", model.ErrInvalidFlight)
	}
	if origin.Code == destination.Code {
		return nil, fmt.Errorf("%w: origin and destination must be different", model.ErrInvalidFlight)
	}

	if req.DepartureTime.IsZero() || req.ArrivalTime.IsZero() || !req.ArrivalTime.After(req.DepartureTime) {
		return nil, fmt.Errorf("%w: arrival_time must be after departure_time", model.ErrInvalidFlight)
	}

	durationMinutes := int(req.ArrivalTime.Sub(req.DepartureTime).Minutes())
	if durationMinutes < 1 {
		return nil, fmt.Errorf("%w: flight duration must be at least 1 minute", model.ErrInvalidFlight)
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = model.FlightStatusScheduled
	}
	if !model.IsValidFlightStatus(status) {
		return nil, fmt.Errorf("%w: unsupported flight status %q", model.ErrInvalidFlight, req.Status)
	}

	fares, err := normalizeAndValidateFares(req.Fares, true)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	flight := &model.Flight{
		FlightNumber:    flightNumber,
		Airline:         airline,
		Origin:          origin,
		Destination:     destination,
		DepartureTime:   req.DepartureTime.UTC(),
		ArrivalTime:     req.ArrivalTime.UTC(),
		DurationMinutes: durationMinutes,
		Aircraft:        strings.TrimSpace(req.Aircraft),
		Status:          status,
		Fares:           fares,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	return s.flightRepository.CreateFlight(ctx, flight)
}

func (s *flightServiceImpl) GetFlightByID(ctx context.Context, id string) (*model.Flight, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, model.ErrInvalidID
	}
	return s.flightRepository.GetFlightByID(ctx, id)
}

func (s *flightServiceImpl) UpdateFlight(ctx context.Context, id string, req model.UpdateFlightRequest) (*model.Flight, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, model.ErrInvalidID
	}

	update := bson.M{}

	if req.DepartureTime != nil || req.ArrivalTime != nil {
		existing, err := s.flightRepository.GetFlightByID(ctx, id)
		if err != nil {
			return nil, err
		}

		dep := existing.DepartureTime
		arr := existing.ArrivalTime
		if req.DepartureTime != nil {
			dep = req.DepartureTime.UTC()
			update["departure_time"] = dep
		}
		if req.ArrivalTime != nil {
			arr = req.ArrivalTime.UTC()
			update["arrival_time"] = arr
		}
		if !arr.After(dep) {
			return nil, fmt.Errorf("%w: arrival_time must be after departure_time", model.ErrInvalidFlight)
		}
		durationMinutes := int(arr.Sub(dep).Minutes())
		if durationMinutes < 1 {
			return nil, fmt.Errorf("%w: flight duration must be at least 1 minute", model.ErrInvalidFlight)
		}
		update["duration_minutes"] = durationMinutes
	}

	if req.Aircraft != nil {
		update["aircraft"] = strings.TrimSpace(*req.Aircraft)
	}

	if req.Status != nil {
		status := strings.ToLower(strings.TrimSpace(*req.Status))
		if !model.IsValidFlightStatus(status) {
			return nil, fmt.Errorf("%w: unsupported flight status %q", model.ErrInvalidFlight, *req.Status)
		}
		update["status"] = status
	}

	if req.Fares != nil {
		fares, err := normalizeAndValidateFares(req.Fares, false)
		if err != nil {
			return nil, err
		}
		update["fares"] = fares
	}

	if len(update) == 0 {
		return nil, fmt.Errorf("%w: at least one field must be provided for update", model.ErrInvalidFlight)
	}

	update["updated_at"] = time.Now().UTC()
	return s.flightRepository.UpdateFlight(ctx, id, update)
}

func (s *flightServiceImpl) DeleteFlight(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return model.ErrInvalidID
	}
	return s.flightRepository.DeleteFlight(ctx, id)
}

func (s *flightServiceImpl) SearchFlights(ctx context.Context, query model.SearchFlightsQuery) (*model.SearchFlightsResponse, error) {
	if query.CabinClass != "" {
		query.CabinClass = strings.ToLower(strings.TrimSpace(query.CabinClass))
		if !model.IsValidCabinClass(query.CabinClass) {
			return nil, model.ErrInvalidCabinClass
		}
	}

	if query.DepartureDate != "" {
		query.DepartureDate = strings.TrimSpace(query.DepartureDate)
		if _, err := time.Parse("2006-01-02", query.DepartureDate); err != nil {
			return nil, fmt.Errorf("%w: date must use YYYY-MM-DD format", model.ErrInvalidFlight)
		}
	}

	if query.Passengers < 0 {
		return nil, fmt.Errorf("%w: passengers must be a positive integer", model.ErrInvalidFlight)
	}
	if query.Passengers == 0 {
		query.Passengers = 1
	}

	if query.MaxPrice < 0 {
		return nil, fmt.Errorf("%w: max_price must not be negative", model.ErrInvalidFlight)
	}

	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = 20
	}
	if query.Limit > 100 {
		query.Limit = 100
	}

	flights, total, err := s.flightRepository.SearchFlights(ctx, query)
	if err != nil {
		return nil, err
	}

	return &model.SearchFlightsResponse{
		Flights: flights,
		Total:   total,
		Page:    query.Page,
		Limit:   query.Limit,
	}, nil
}

func (s *flightServiceImpl) ListActiveRoutes(ctx context.Context) ([]model.Route, error) {
	return s.flightRepository.ListActiveRoutes(ctx)
}

func (s *flightServiceImpl) HoldSeats(ctx context.Context, flightID string, req model.SeatHoldRequest) (*model.SeatHold, error) {
	flightID = strings.TrimSpace(flightID)
	if flightID == "" {
		return nil, model.ErrInvalidID
	}

	cabinClass := strings.ToLower(strings.TrimSpace(req.CabinClass))
	if !model.IsValidCabinClass(cabinClass) {
		return nil, model.ErrInvalidCabinClass
	}

	if req.Seats < 1 || req.Seats > maxSeatsPerHold {
		return nil, fmt.Errorf("%w: seats must be between 1 and %d", model.ErrInvalidFlight, maxSeatsPerHold)
	}

	ttlMinutes := req.TTLMinutes
	if ttlMinutes == 0 {
		ttlMinutes = defaultHoldTTLMinutes
	}
	if ttlMinutes < 1 || ttlMinutes > maxHoldTTLMinutes {
		return nil, fmt.Errorf("%w: ttl_minutes must be between 1 and %d", model.ErrInvalidFlight, maxHoldTTLMinutes)
	}

	flight, err := s.flightRepository.ReserveSeats(ctx, flightID, cabinClass, req.Seats)
	if err != nil {
		return nil, err
	}

	var unitPrice int64
	currency := defaultCurrency
	for _, fare := range flight.Fares {
		if fare.CabinClass == cabinClass {
			unitPrice = fare.Price
			if fare.Currency != "" {
				currency = fare.Currency
			}
			break
		}
	}

	ttl := time.Duration(ttlMinutes) * time.Minute
	hold := model.SeatHold{
		HoldID:     uuid.New().String(),
		FlightID:   flightID,
		CabinClass: cabinClass,
		Seats:      req.Seats,
		UnitPrice:  unitPrice,
		TotalPrice: unitPrice * int64(req.Seats),
		Currency:   currency,
		ExpiresAt:  time.Now().UTC().Add(ttl),
	}

	if err := s.flightRepository.StoreSeatHold(ctx, hold, ttl); err != nil {
		// Compensate so seats are not leaked if Redis fails.
		if restoreErr := s.flightRepository.RestoreSeats(ctx, flightID, cabinClass, req.Seats); restoreErr != nil {
			log.Printf("Failed to restore %d seats for flight %s after Redis error: %v", req.Seats, flightID, restoreErr)
		}
		return nil, err
	}

	return &hold, nil
}

func (s *flightServiceImpl) ConfirmSeatHold(ctx context.Context, holdID string) (*model.SeatHold, error) {
	holdID = strings.TrimSpace(holdID)
	if holdID == "" {
		return nil, model.ErrHoldNotFound
	}

	return s.flightRepository.ConsumeSeatHold(ctx, holdID)
}

func (s *flightServiceImpl) ReleaseSeatHold(ctx context.Context, holdID string) (*model.SeatHold, error) {
	holdID = strings.TrimSpace(holdID)
	if holdID == "" {
		return nil, model.ErrHoldNotFound
	}

	hold, err := s.flightRepository.ConsumeSeatHold(ctx, holdID)
	if err != nil {
		return nil, err
	}

	if err := s.flightRepository.RestoreSeats(ctx, hold.FlightID, hold.CabinClass, hold.Seats); err != nil {
		return nil, err
	}

	return hold, nil
}

func normalizeAirport(a model.Airport) model.Airport {
	return model.Airport{
		Code:     strings.ToUpper(strings.TrimSpace(a.Code)),
		Name:     strings.TrimSpace(a.Name),
		City:     strings.TrimSpace(a.City),
		Country:  strings.TrimSpace(a.Country),
		Terminal: strings.TrimSpace(a.Terminal),
	}
}

func normalizeAndValidateFares(fares []model.CabinFare, defaultAvailableToTotal bool) ([]model.CabinFare, error) {
	if len(fares) == 0 {
		return nil, fmt.Errorf("%w: at least one cabin fare is required", model.ErrInvalidFlight)
	}

	seen := make(map[string]struct{}, len(fares))
	normalized := make([]model.CabinFare, 0, len(fares))

	for _, fare := range fares {
		cabin := strings.ToLower(strings.TrimSpace(fare.CabinClass))
		if !model.IsValidCabinClass(cabin) {
			return nil, fmt.Errorf("%w: %q", model.ErrInvalidCabinClass, fare.CabinClass)
		}
		if _, dup := seen[cabin]; dup {
			return nil, fmt.Errorf("%w: duplicate cabin class %q", model.ErrInvalidFlight, cabin)
		}
		seen[cabin] = struct{}{}

		if fare.Price <= 0 {
			return nil, fmt.Errorf("%w: fare price for %s must be greater than 0", model.ErrInvalidFlight, cabin)
		}
		if fare.TotalSeats <= 0 {
			return nil, fmt.Errorf("%w: total_seats for %s must be greater than 0", model.ErrInvalidFlight, cabin)
		}

		available := fare.AvailableSeats
		if defaultAvailableToTotal && available == 0 {
			available = fare.TotalSeats
		}
		if available < 0 || available > fare.TotalSeats {
			return nil, fmt.Errorf("%w: available_seats for %s must be between 0 and total_seats", model.ErrInvalidFlight, cabin)
		}
		if fare.BaggageKg < 0 || fare.CabinBaggageKg < 0 {
			return nil, fmt.Errorf("%w: baggage allowances cannot be negative", model.ErrInvalidFlight)
		}

		currency := strings.ToUpper(strings.TrimSpace(fare.Currency))
		if currency == "" {
			currency = defaultCurrency
		}

		normalized = append(normalized, model.CabinFare{
			CabinClass:     cabin,
			Price:          fare.Price,
			Currency:       currency,
			TotalSeats:     fare.TotalSeats,
			AvailableSeats: available,
			BaggageKg:      fare.BaggageKg,
			CabinBaggageKg: fare.CabinBaggageKg,
			Refundable:     fare.Refundable,
			Reschedulable:  fare.Reschedulable,
		})
	}

	return normalized, nil
}
