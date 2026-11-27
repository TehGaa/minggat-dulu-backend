package repository

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"minggat-dulu-backend/internal/catalog/model"
	"minggat-dulu-backend/internal/pkg/config"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	flightsCollection    = "flights"
	flightCachePrefix    = "catalog:flight:"
	activeRoutesCacheKey = "catalog:flight:routes"
	seatHoldPrefix       = "catalog:flight:hold:"
	flightCacheTTL       = 2 * time.Minute
	activeRoutesCacheTTL = 5 * time.Minute
)

type FlightRepository interface {
	EnsureIndexes(ctx context.Context) error
	CreateFlight(ctx context.Context, flight *model.Flight) (*model.Flight, error)
	GetFlightByID(ctx context.Context, id string) (*model.Flight, error)
	UpdateFlight(ctx context.Context, id string, update bson.M) (*model.Flight, error)
	DeleteFlight(ctx context.Context, id string) error
	SearchFlights(ctx context.Context, query model.SearchFlightsQuery) ([]model.Flight, int64, error)
	ListActiveRoutes(ctx context.Context) ([]model.Route, error)
	ReserveSeats(ctx context.Context, flightID, cabinClass string, seats int) (*model.Flight, error)
	RestoreSeats(ctx context.Context, flightID, cabinClass string, seats int) error
	StoreSeatHold(ctx context.Context, hold model.SeatHold, ttl time.Duration) error
	ConsumeSeatHold(ctx context.Context, holdID string) (*model.SeatHold, error)
}

type flightRepositoryImpl struct {
	client *mongo.Client
	conf   *config.Config
	r      *redis.Client
}

func NewFlightRepository(client *mongo.Client, conf *config.Config, r *redis.Client) FlightRepository {
	return &flightRepositoryImpl{
		client: client,
		conf:   conf,
		r:      r,
	}
}

func (f *flightRepositoryImpl) collection() *mongo.Collection {
	return f.client.Database(f.conf.DBName).Collection(flightsCollection)
}

func (f *flightRepositoryImpl) EnsureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "origin.code", Value: 1},
				{Key: "destination.code", Value: 1},
				{Key: "departure_time", Value: 1},
				{Key: "status", Value: 1},
			},
		},
		{
			Keys: bson.D{
				{Key: "flight_number", Value: 1},
				{Key: "departure_time", Value: 1},
			},
		},
	}

	_, err := f.collection().Indexes().CreateMany(ctx, indexes)
	return err
}

func (f *flightRepositoryImpl) CreateFlight(ctx context.Context, flight *model.Flight) (*model.Flight, error) {
	res, err := f.collection().InsertOne(ctx, flight)
	if err != nil {
		return nil, err
	}

	if oid, ok := res.InsertedID.(bson.ObjectID); ok {
		flight.ID = oid
	}

	f.cacheFlight(ctx, flight)
	f.invalidateRoutesCache(ctx)
	return flight, nil
}

func (f *flightRepositoryImpl) GetFlightByID(ctx context.Context, id string) (*model.Flight, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, model.ErrInvalidID
	}

	if cached := f.getCachedFlight(ctx, id); cached != nil {
		return cached, nil
	}

	var flight model.Flight
	err = f.collection().FindOne(ctx, bson.M{"_id": oid}).Decode(&flight)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, model.ErrFlightNotFound
		}
		return nil, err
	}

	f.cacheFlight(ctx, &flight)
	return &flight, nil
}

func (f *flightRepositoryImpl) UpdateFlight(ctx context.Context, id string, update bson.M) (*model.Flight, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, model.ErrInvalidID
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updated model.Flight
	err = f.collection().FindOneAndUpdate(
		ctx,
		bson.M{"_id": oid},
		bson.M{"$set": update},
		opts,
	).Decode(&updated)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, model.ErrFlightNotFound
		}
		return nil, err
	}

	f.invalidateFlightCache(ctx, id)
	f.invalidateRoutesCache(ctx)
	return &updated, nil
}

func (f *flightRepositoryImpl) DeleteFlight(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return model.ErrInvalidID
	}

	res, err := f.collection().DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return model.ErrFlightNotFound
	}

	f.invalidateFlightCache(ctx, id)
	f.invalidateRoutesCache(ctx)
	return nil
}

func (f *flightRepositoryImpl) SearchFlights(ctx context.Context, query model.SearchFlightsQuery) ([]model.Flight, int64, error) {
	filter := bson.M{
		"status": model.FlightStatusScheduled,
	}

	if origin := strings.ToUpper(strings.TrimSpace(query.Origin)); origin != "" {
		filter["origin.code"] = origin
	}

	if dest := strings.ToUpper(strings.TrimSpace(query.Destination)); dest != "" {
		filter["destination.code"] = dest
	}

	if airline := strings.ToUpper(strings.TrimSpace(query.AirlineCode)); airline != "" {
		filter["airline.code"] = airline
	}

	if dateStr := strings.TrimSpace(query.DepartureDate); dateStr != "" {
		dayStart, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, 0, model.ErrInvalidFlight
		}
		dayEnd := dayStart.Add(24 * time.Hour)
		filter["departure_time"] = bson.M{
			"$gte": dayStart,
			"$lt":  dayEnd,
		}
	}

	passengers := query.Passengers
	if passengers < 1 {
		passengers = 1
	}

	fareMatch := bson.M{
		"available_seats": bson.M{"$gte": passengers},
	}
	if cabin := strings.ToLower(strings.TrimSpace(query.CabinClass)); cabin != "" {
		fareMatch["cabin_class"] = cabin
	}
	if query.MaxPrice > 0 {
		fareMatch["price"] = bson.M{"$lte": query.MaxPrice}
	}
	filter["fares"] = bson.M{"$elemMatch": fareMatch}

	total, err := f.collection().CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	sortOrder := bson.D{{Key: "departure_time", Value: 1}}
	switch strings.ToLower(strings.TrimSpace(query.SortBy)) {
	case "duration_asc":
		sortOrder = bson.D{{Key: "duration_minutes", Value: 1}, {Key: "departure_time", Value: 1}}
	case "price_asc":
		sortOrder = bson.D{{Key: "fares.price", Value: 1}, {Key: "departure_time", Value: 1}}
	case "price_desc":
		sortOrder = bson.D{{Key: "fares.price", Value: -1}, {Key: "departure_time", Value: 1}}
	}

	page := query.Page
	if page < 1 {
		page = 1
	}
	limit := query.Limit
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	skip := int64((page - 1) * limit)

	findOpts := options.Find().
		SetSort(sortOrder).
		SetSkip(skip).
		SetLimit(int64(limit))

	cursor, err := f.collection().Find(ctx, filter, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	flights := make([]model.Flight, 0)
	if err := cursor.All(ctx, &flights); err != nil {
		return nil, 0, err
	}

	return flights, total, nil
}

func (f *flightRepositoryImpl) ListActiveRoutes(ctx context.Context) ([]model.Route, error) {
	if cached, ok := f.getCachedRoutes(ctx); ok {
		return cached, nil
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"status": model.FlightStatusScheduled}}},
		{{Key: "$group", Value: bson.M{
			"_id": bson.M{
				"origin_code":      "$origin.code",
				"destination_code": "$destination.code",
			},
			"origin":       bson.M{"$first": "$origin"},
			"destination":  bson.M{"$first": "$destination"},
			"flight_count": bson.M{"$sum": 1},
		}}},
		{{Key: "$project", Value: bson.M{
			"_id":          0,
			"origin":       1,
			"destination":  1,
			"flight_count": 1,
		}}},
		{{Key: "$sort", Value: bson.D{
			{Key: "origin.code", Value: 1},
			{Key: "destination.code", Value: 1},
		}}},
	}

	cursor, err := f.collection().Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	routes := make([]model.Route, 0)
	if err := cursor.All(ctx, &routes); err != nil {
		return nil, err
	}

	f.cacheRoutes(ctx, routes)
	return routes, nil
}

func (f *flightRepositoryImpl) ReserveSeats(ctx context.Context, flightID, cabinClass string, seats int) (*model.Flight, error) {
	oid, err := bson.ObjectIDFromHex(flightID)
	if err != nil {
		return nil, model.ErrInvalidID
	}

	filter := bson.M{
		"_id":    oid,
		"status": model.FlightStatusScheduled,
		"fares": bson.M{
			"$elemMatch": bson.M{
				"cabin_class":     cabinClass,
				"available_seats": bson.M{"$gte": seats},
			},
		},
	}

	update := bson.M{
		"$inc": bson.M{"fares.$.available_seats": -seats},
		"$set": bson.M{"updated_at": time.Now().UTC()},
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updated model.Flight
	err = f.collection().FindOneAndUpdate(ctx, filter, update, opts).Decode(&updated)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			// Distinguish between missing flight and insufficient seats/ineligible status.
			count, countErr := f.collection().CountDocuments(ctx, bson.M{"_id": oid})
			if countErr == nil && count == 0 {
				return nil, model.ErrFlightNotFound
			}
			return nil, model.ErrInsufficientSeats
		}
		return nil, err
	}

	f.invalidateFlightCache(ctx, flightID)
	return &updated, nil
}

func (f *flightRepositoryImpl) RestoreSeats(ctx context.Context, flightID, cabinClass string, seats int) error {
	oid, err := bson.ObjectIDFromHex(flightID)
	if err != nil {
		return model.ErrInvalidID
	}

	filter := bson.M{
		"_id":               oid,
		"fares.cabin_class": cabinClass,
	}

	update := bson.M{
		"$inc": bson.M{"fares.$.available_seats": seats},
		"$set": bson.M{"updated_at": time.Now().UTC()},
	}

	res, err := f.collection().UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return model.ErrFlightNotFound
	}

	f.invalidateFlightCache(ctx, flightID)
	return nil
}

func (f *flightRepositoryImpl) StoreSeatHold(ctx context.Context, hold model.SeatHold, ttl time.Duration) error {
	payload, err := json.Marshal(hold)
	if err != nil {
		return err
	}

	return f.r.Set(ctx, seatHoldPrefix+hold.HoldID, payload, ttl).Err()
}

func (f *flightRepositoryImpl) ConsumeSeatHold(ctx context.Context, holdID string) (*model.SeatHold, error) {
	raw, err := f.r.GetDel(ctx, seatHoldPrefix+holdID).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, model.ErrHoldNotFound
		}
		return nil, err
	}

	var hold model.SeatHold
	if err := json.Unmarshal([]byte(raw), &hold); err != nil {
		return nil, err
	}

	return &hold, nil
}

func (f *flightRepositoryImpl) getCachedFlight(ctx context.Context, id string) *model.Flight {
	if f.r == nil {
		return nil
	}

	raw, err := f.r.Get(ctx, flightCachePrefix+id).Result()
	if err != nil {
		return nil
	}

	var flight model.Flight
	if err := json.Unmarshal([]byte(raw), &flight); err != nil {
		return nil
	}

	return &flight
}

func (f *flightRepositoryImpl) cacheFlight(ctx context.Context, flight *model.Flight) {
	if f.r == nil || flight == nil || flight.ID.IsZero() {
		return
	}

	payload, err := json.Marshal(flight)
	if err != nil {
		return
	}

	if err := f.r.Set(ctx, flightCachePrefix+flight.ID.Hex(), payload, flightCacheTTL).Err(); err != nil {
		log.Printf("Failed to cache flight %s: %v", flight.ID.Hex(), err)
	}
}

func (f *flightRepositoryImpl) invalidateFlightCache(ctx context.Context, id string) {
	if f.r == nil {
		return
	}

	if err := f.r.Del(ctx, flightCachePrefix+id).Err(); err != nil {
		log.Printf("Failed to invalidate flight cache %s: %v", id, err)
	}
}

func (f *flightRepositoryImpl) getCachedRoutes(ctx context.Context) ([]model.Route, bool) {
	if f.r == nil {
		return nil, false
	}

	raw, err := f.r.Get(ctx, activeRoutesCacheKey).Result()
	if err != nil {
		return nil, false
	}

	routes := make([]model.Route, 0)
	if err := json.Unmarshal([]byte(raw), &routes); err != nil {
		return nil, false
	}

	return routes, true
}

func (f *flightRepositoryImpl) cacheRoutes(ctx context.Context, routes []model.Route) {
	if f.r == nil {
		return
	}

	payload, err := json.Marshal(routes)
	if err != nil {
		return
	}

	if err := f.r.Set(ctx, activeRoutesCacheKey, payload, activeRoutesCacheTTL).Err(); err != nil {
		log.Printf("Failed to cache active routes: %v", err)
	}
}

func (f *flightRepositoryImpl) invalidateRoutesCache(ctx context.Context) {
	if f.r == nil {
		return
	}

	if err := f.r.Del(ctx, activeRoutesCacheKey).Err(); err != nil {
		log.Printf("Failed to invalidate active routes cache: %v", err)
	}
}
