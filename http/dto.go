package httpS

import (
	"errors"
	"time"
)

// DTO - Data Transer Object
type TaskDTO struct {
	Title       string
	Description string
}

func (t TaskDTO) ValidateForCreate() error {
	if t.Title == "" {
		return errors.New("title is empry")
	}

	if t.Description == "" {
		return errors.New("description is empty")
	}

	return nil
}

type CompleteTaskDTO struct {
	IsDone bool
}

type ErrorDTO struct {
	Message string
	Time    time.Time
}
