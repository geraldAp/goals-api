package routes

import (
	"net/http"

	"github.com/geraldAp/goals-api/internal/handlers"
)

func RegisterRoutes(mux *http.ServeMux, goalHandler *handlers.GoalHandler) {
	mux.HandleFunc("GET /goals", goalHandler.GetGoals)
	mux.HandleFunc("POST /goals", goalHandler.CreateGoal)
	mux.HandleFunc("GET /goals/{id}", goalHandler.GetGoal)
	mux.HandleFunc("PUT /goals/{id}", goalHandler.UpdateGoal)
	mux.HandleFunc("DELETE /goals/{id}", goalHandler.DeleteGoal)
}
