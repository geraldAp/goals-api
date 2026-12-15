package handlers

import (
	"fmt"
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
	fmt.Fprintln(w, "Fetching all goals")
}
