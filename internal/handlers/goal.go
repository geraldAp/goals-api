package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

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

func (h *GoalHandler) GetGoal(w http.ResponseWriter, r *http.Request) {
	//converting the string to an integer
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		http.Error(w, "Invalid Goal ID", http.StatusBadRequest)
		return
	}

	goal, exists := h.service.GetGoalById(id)

	if !exists {
		http.Error(w, "Goal not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(goal)

}

func (h *GoalHandler) CreateGoal(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)

	if err != nil {
		http.Error(w, "The Fields are not valid", http.StatusBadRequest)
		return
	}

	goal := h.service.CreateGoal(body.Title)

	w.Header().Set("Content-Type", "application/json")
	// should have sent a 201 status
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(goal)
}

func (h *GoalHandler) DeleteGoal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		http.Error(w, "Invalid Goal ID", http.StatusBadRequest)
		return
	}

	isTrue := h.service.DeleteGoal(id)

	if !isTrue {
		http.Error(w, "This Goal does not exist", http.StatusBadRequest)
	}

	w.WriteHeader(http.StatusNoContent)

}
