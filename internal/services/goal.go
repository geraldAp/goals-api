package services

import (
	"sync"

	"github.com/geraldAp/goals-api/internal/models"
)

type GoalService struct {
	goals  map[int]models.Goal
	nextID int          // tracking id
	mu     sync.RWMutex // to protect concurrent writes
}

func NewGoalService(goals map[int]models.Goal) *GoalService {
	return &GoalService{
		goals: goals,
	}
}

func (s *GoalService) GetGoals() []models.Goal {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// initialize a slice so we can return the goals back as a slice  (type , length , capacity)
	goals := make([]models.Goal, 0, len(s.goals))
	//ignoring the index thus _
	for _, goal := range s.goals {
		goals = append(goals, goal)
	}
	return goals
}

func (s *GoalService) GetGoalById(id int) (models.Goal, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	goal, exists := s.goals[id]

	return goal, exists
}

func (s *GoalService) CreateGoal(title string) models.Goal {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++

	goal := models.Goal{
		ID:    s.nextID,
		Title: title,
	}

	s.goals[goal.ID] = goal

	return goal
}

func (s *GoalService) UpdateGoal(id int, title string) (models.Goal, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	goal, exists := s.goals[id]

	if !exists {
		return models.Goal{}, false
	}

	goal.Title = title
	s.goals[id] = goal

	return goal, true
}


func (s *GoalService) DeleteGoal(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.goals[id]; !exists {
		return false
	}

	delete(s.goals, id)

	return true
}
