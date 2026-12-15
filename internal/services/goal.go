package services

import (
	"github.com/geraldAp/goals-api/internal/models"
)

type GoalService struct {
	goals map[int]models.Goal
}

func NewGoalService(goals map[int]models.Goal) *GoalService {
	return &GoalService{
		goals: goals,
	}
}
