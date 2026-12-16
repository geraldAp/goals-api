package services

import (
	"database/sql"

	"github.com/geraldAp/goals-api/internal/models"
)

type GoalService struct {
	db *sql.DB
}

func NewGoalService(db *sql.DB) *GoalService {
	return &GoalService{
		db: db,
	}
}

func (s *GoalService) GetGoals() ([]models.Goal, error) {
	query := `SELECT id , title , createdAt , updatedAt FROM goals ORDER by id DESC`

	rows, err := s.db.Query(query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	goals := make([]models.Goal, 0)

	for rows.Next() {
		var goal models.Goal

		err := rows.Scan(
			&goal.ID,
			&goal.Title,
			&goal.CreatedAt,
			&goal.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		goals = append(goals, goal)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return goals, err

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
