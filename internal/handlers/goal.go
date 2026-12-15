package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/geraldAp/goals-api/internal/services"
)

type GoalHandler struct {
	service *services.GoalService
}

func NewGoalHandler(service *services.GoalService) *GoalHandler {
	return &GoalHandler{
		service: service,
	}
}

func (h *GoalHandler) GetGoals(w http.ResponseWriter, r *http.Request) {
	goals := h.service.GetGoals()

	// ensuring the content type is not text plain 
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)


	json.NewEncoder(w).Encode(goals)

}


