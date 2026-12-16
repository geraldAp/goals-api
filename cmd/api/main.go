package main

import (
	"log"
	"net/http"

	"github.com/geraldAp/goals-api/internal/handlers"
	"github.com/geraldAp/goals-api/internal/models"
	"github.com/geraldAp/goals-api/internal/routes"
	"github.com/geraldAp/goals-api/internal/services"
)

func main() {
	mux := http.NewServeMux()
	goals := make(map[int]models.Goal)
	goalService := services.NewGoalService(goals)
	goalHandler := handlers.NewGoalHandler(goalService)
	routes.RegisterRoutes(mux, goalHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}

}
