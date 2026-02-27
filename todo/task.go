package todo

import "time"

type Task struct {
	Title       string
	Description string
	IsDone      bool
	StartTime   time.Time
	DoneTime    *time.Time
}

func NewTask(title string, description string) Task {
	if title == "" {
		return Task{}
	}

	return Task{
		Title:       title,
		Description: description,
		StartTime:   time.Now(),
		DoneTime:    nil,
	}
}

func (t *Task) Completed() {
	if t.IsDone == true {
		return
	}

	doneTime := time.Now()

	t.IsDone = true
	t.DoneTime = &doneTime
}

func (t *Task) UnCompleted() {
	if t.IsDone == false {
		return
	}

	t.IsDone = false
	t.DoneTime = nil
}
