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
	query := `SELECT id , title , created_at , updated_at FROM goals ORDER by id DESC`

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

	return goals, nil

}

func (s *GoalService) GetGoalById(id int) (models.Goal, error) {
	query := `SELECT id , title , created_at , updated_at FROM goals where id = $1`

	var goal models.Goal

	err := s.db.QueryRow(query, id).Scan(
		&goal.ID,
		&goal.Title,
		&goal.CreatedAt,
		&goal.UpdatedAt,
	)

	if err != nil {
		return models.Goal{}, err
	}

	return goal, nil

}

func (s *GoalService) CreateGoal(title string) (models.Goal, error) {
	query := `
        INSERT INTO goals (title)
        VALUES ($1)
        RETURNING id, title, created_at, updated_at
    `

	var goal models.Goal

	err := s.db.QueryRow(query, title).Scan(
		&goal.ID,
		&goal.Title,
		&goal.CreatedAt,
		&goal.UpdatedAt,
	)

	if err != nil {
		return models.Goal{}, err
	}

	return goal, nil
}

func (s *GoalService) UpdateGoal(id int, title string) (models.Goal, error) {
	query := `
        UPDATE goals
        SET title = $1, updated_at = NOW()
        WHERE id = $2
        RETURNING id, title, created_at, updated_at
    `

	var goal models.Goal

	err := s.db.QueryRow(query, title, id).Scan(
		&goal.ID,
		&goal.Title,
		&goal.CreatedAt,
		&goal.UpdatedAt,
	)

	if err != nil {
		return models.Goal{}, err
	}

	return goal, nil
}

func (s *GoalService) DeleteGoal(id int) error {
	query := `
        DELETE FROM goals
        WHERE id = $1
    `

	result, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
