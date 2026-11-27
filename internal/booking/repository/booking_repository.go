package repository

import (
	"context"
	"errors"
	"strings"

	"minggat-dulu-backend/internal/booking/model"
	"minggat-dulu-backend/internal/pkg/config"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const bookingsCollection = "bookings"

type BookingRepository interface {
	EnsureIndexes(ctx context.Context) error
	CreateBooking(ctx context.Context, booking *model.Booking) (*model.Booking, error)
	GetBookingByID(ctx context.Context, id string) (*model.Booking, error)
	GetBookingsByUserID(ctx context.Context, userID, catalogType string) ([]model.Booking, error)
	DeleteBooking(ctx context.Context, id string) error
}

type bookingRepositoryImpl struct {
	client *mongo.Client
	conf   *config.Config
	r      *redis.Client
}

func NewBookingRepository(client *mongo.Client, conf *config.Config, r *redis.Client) BookingRepository {
	return &bookingRepositoryImpl{
		client: client,
		conf:   conf,
		r:      r,
	}
}

func (b *bookingRepositoryImpl) collection() *mongo.Collection {
	return b.client.Database(b.conf.DBName).Collection(bookingsCollection)
}

func (b *bookingRepositoryImpl) EnsureIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "catalog_type", Value: 1},
				{Key: "created_at", Value: -1},
			},
		},
		{
			Keys:    bson.D{{Key: "booking_code", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	}

	_, err := b.collection().Indexes().CreateMany(ctx, indexes)
	return err
}

func (b *bookingRepositoryImpl) CreateBooking(ctx context.Context, booking *model.Booking) (*model.Booking, error) {
	res, err := b.collection().InsertOne(ctx, booking)
	if err != nil {
		return nil, err
	}

	if oid, ok := res.InsertedID.(bson.ObjectID); ok {
		booking.ID = oid
	}

	return booking, nil
}

func (b *bookingRepositoryImpl) GetBookingByID(ctx context.Context, id string) (*model.Booking, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, model.ErrInvalidID
	}

	var booking model.Booking
	err = b.collection().FindOne(ctx, bson.M{"_id": oid}).Decode(&booking)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, model.ErrBookingNotFound
		}
		return nil, err
	}

	return &booking, nil
}

func (b *bookingRepositoryImpl) GetBookingsByUserID(ctx context.Context, userID, catalogType string) ([]model.Booking, error) {
	userObjectID, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, model.ErrInvalidID
	}

	filter := bson.M{"user_id": userObjectID}
	if ct := strings.ToLower(strings.TrimSpace(catalogType)); ct != "" {
		filter["catalog_type"] = ct
	}

	findOpts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := b.collection().Find(ctx, filter, findOpts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	bookings := make([]model.Booking, 0)
	if err := cursor.All(ctx, &bookings); err != nil {
		return nil, err
	}

	return bookings, nil
}

func (b *bookingRepositoryImpl) DeleteBooking(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return model.ErrInvalidID
	}

	res, err := b.collection().DeleteOne(ctx, bson.M{"_id": oid})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return model.ErrBookingNotFound
	}

	return nil
}
