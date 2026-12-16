package main

import (
	"log"
	"net/http"

	"github.com/geraldAp/goals-api/internal/db"
	"github.com/joho/godotenv"

	"github.com/geraldAp/goals-api/internal/handlers"
	"github.com/geraldAp/goals-api/internal/models"
	"github.com/geraldAp/goals-api/internal/routes"
	"github.com/geraldAp/goals-api/internal/services"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal(err)
	}

	conn, err := db.Connect()

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	log.Println("Database connected successfully")

	mux := http.NewServeMux()
	goals := make(map[int]models.Goal)

	goalService := services.NewGoalService(goals)
	goalHandler := handlers.NewGoalHandler(goalService)
	routes.RegisterRoutes(mux, goalHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("Starting server on port 8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}

}
