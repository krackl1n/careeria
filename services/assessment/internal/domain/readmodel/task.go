package readmodel

import (
	"github.com/google/uuid"

	"github.com/krackl1n/careeria/services/assessment/internal/domain/task"
)

type Task struct {
	ID           uuid.UUID
	Title        string
	Instructions string
	MaximumScore uint64
	Position     uint32
	Languages    []string
}

func VisibleTasks(tasks []task.Task) []Task {
	result := make([]Task, len(tasks))
	for i, t := range tasks {
		result[i] = Task{
			ID:           t.ID(),
			Title:        t.Title(),
			Instructions: t.Instructions(),
			MaximumScore: t.MaximumScore(),
			Position:     t.Position(),
			Languages:    t.Languages(),
		}
	}
	return result
}
