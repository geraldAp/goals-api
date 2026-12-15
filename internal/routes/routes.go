package routes

import (
	"net/http"

	"github.com/geraldAp/goals-api/internal/handlers"
)

func RegisterRoutes(mux *http.ServeMux, goalHandler *handlers.GoalHandler) {
	mux.HandleFunc("GET /goals", goalHandler.GetGoals)
}
