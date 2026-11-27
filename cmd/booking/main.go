package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"minggat-dulu-backend/internal/booking/handler"
	"minggat-dulu-backend/internal/booking/repository"
	"minggat-dulu-backend/internal/booking/service"
	"minggat-dulu-backend/internal/pkg/config"
	"minggat-dulu-backend/internal/pkg/database"
	customMiddleware "minggat-dulu-backend/internal/pkg/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	fmt.Printf("Booking Service starting on :%s...\n", port)

	conf := config.GetConfig()

	dbClient := database.GetMongoClient(conf.MongoURI)
	redisClient := database.GetRedisClient(conf.RedisUri)

	defer func() {
		if err := dbClient.Disconnect(context.Background()); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()

	bookingRepository := repository.NewBookingRepository(dbClient, conf, redisClient)
	indexCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := bookingRepository.EnsureIndexes(indexCtx); err != nil {
		log.Printf("Warning: failed to ensure booking indexes: %v", err)
	}
	cancel()

	bookingService := service.NewBookingService(bookingRepository)
	bookingHandler := handler.NewBookingHandler(bookingService)

	r := chi.NewRouter()

	customMiddleware.InitMiddleware()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("Booking Service OK"))
		})

		r.Route("/bookings", func(r chi.Router) {
			r.Use(customMiddleware.AuthMiddleware)
			r.Use(customMiddleware.ApiMiddleware)

			r.Get("/", bookingHandler.GetBookingsByUserID)
			r.Post("/", bookingHandler.CreateBooking)
			r.Get("/{id}", bookingHandler.GetBookingByID)
			r.Delete("/{id}", bookingHandler.DeleteBooking)
		})
	})

	log.Fatal(http.ListenAndServe(":"+port, r))
}
