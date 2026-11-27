package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"minggat-dulu-backend/internal/catalog/handler"
	"minggat-dulu-backend/internal/catalog/repository"
	"minggat-dulu-backend/internal/catalog/service"
	"minggat-dulu-backend/internal/pkg/config"
	"minggat-dulu-backend/internal/pkg/database"
	customMiddleware "minggat-dulu-backend/internal/pkg/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}

	fmt.Printf("Catalog Service (Flights) starting on :%s...\n", port)

	conf := config.GetConfig()

	mongoClient := database.GetMongoClient(conf.MongoURI)
	redisClient := database.GetRedisClient(conf.RedisUri)

	defer func() {
		if err := mongoClient.Disconnect(context.Background()); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()

	flightRepository := repository.NewFlightRepository(mongoClient, conf, redisClient)
	indexCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := flightRepository.EnsureIndexes(indexCtx); err != nil {
		log.Printf("Warning: failed to ensure flight indexes: %v", err)
	}
	cancel()

	flightService := service.NewFlightService(flightRepository)
	flightHandler := handler.NewFlightHandler(flightService)

	r := chi.NewRouter()

	customMiddleware.InitMiddleware()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("Catalog Service OK"))
		})

		r.Route("/flights", func(r chi.Router) {
			// Catalog browsing, search & flight management endpoints (API key required)
			r.Group(func(r chi.Router) {
				r.Use(customMiddleware.ApiMiddleware)
				r.Get("/", flightHandler.SearchFlights)
				r.Get("/routes", flightHandler.ListActiveRoutes)
				r.Get("/{id}", flightHandler.GetFlightByID)

				r.Post("/", flightHandler.CreateFlight)
				r.Put("/{id}", flightHandler.UpdateFlight)
				r.Delete("/{id}", flightHandler.DeleteFlight)
			})

			// Authenticated checkout seat-hold endpoints
			r.Group(func(r chi.Router) {
				r.Use(customMiddleware.AuthMiddleware)
				r.Use(customMiddleware.ApiMiddleware)

				r.Post("/{id}/holds", flightHandler.HoldSeats)
				r.Post("/holds/{holdId}/confirm", flightHandler.ConfirmSeatHold)
				r.Post("/holds/{holdId}/release", flightHandler.ReleaseSeatHold)
			})
		})
	})

	log.Fatal(http.ListenAndServe(":"+port, r))
}
