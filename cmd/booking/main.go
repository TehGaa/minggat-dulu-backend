package main

import (
	"fmt"
	"log"
	"net/http"

	handler "minggat-dulu-backend/internal/booking/handler"
	repository "minggat-dulu-backend/internal/booking/repository"
	service "minggat-dulu-backend/internal/booking/service"
	customMiddleware "minggat-dulu-backend/internal/pkg/middleware"

	conf "minggat-dulu-backend/internal/pkg/config"
	database "minggat-dulu-backend/internal/pkg/database"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	fmt.Println("Booking Service starting on :8083...")

	config := conf.GetConfig()

	dbClient := database.GetMongoClient(config.MongoURI)
	redisClient := database.GetRedisClient(config.RedisUri)

	bookingRepository := repository.NewBookingRepository(dbClient, config, redisClient)
	bookingService := service.NewBookingService(bookingRepository)
	bookingHandler := handler.NewBookingHandler(bookingService)

	r := chi.NewRouter()

	customMiddleware.InitMiddleware()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Booking Service OK"))
		})

		r.Group(func(r chi.Router) {
			r.Use(customMiddleware.AuthMiddleware)
			r.Use(customMiddleware.ApiMiddleware)

			r.Post("/", func(w http.ResponseWriter, r *http.Request) {
				bookingHandler.GetBookingsByUserId(w, r)
			})

			r.Post("/create", func(w http.ResponseWriter, r *http.Request) {
				bookingHandler.CreateBookingsByUserId(w, r)
			})
		})
	})

	log.Fatal(http.ListenAndServe(":8083", r))
}
