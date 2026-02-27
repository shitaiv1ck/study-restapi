package todo

import "sync"

type TaskList struct {
	list map[string]Task
	mtx  sync.RWMutex
}

func NewTaskList() TaskList {
	return TaskList{
		list: make(map[string]Task),
	}
}

func (tl *TaskList) Add(tusk Task) error {
	defer tl.mtx.RUnlock()

	tl.mtx.RLock()

	if _, ok := tl.list[tusk.Title]; !ok {
		tl.list[tusk.Title] = tusk
		return nil
	}

	return ErrTaskAlredyExists
}

func (tl *TaskList) GetTask(title string) (Task, error) {
	defer tl.mtx.Unlock()

	tl.mtx.Lock()

	if tusk, ok := tl.list[title]; ok {
		return tusk, nil
	} else {
		return Task{}, ErrTaskNotFound
	}
}

func (tl *TaskList) GetAllTask() map[string]Task {
	defer tl.mtx.RUnlock()

	tl.mtx.RLock()

	list := make(map[string]Task)

	for k, v := range tl.list {
		list[k] = v
	}

	return list
}

func (tl *TaskList) GetUnfulfieldTasks() map[string]Task {
	defer tl.mtx.RUnlock()

	tl.mtx.RLock()

	unfulfieldTasks := make(map[string]Task)
	for k, v := range tl.list {
		if !v.IsDone {
			unfulfieldTasks[k] = v
		}
	}

	return unfulfieldTasks
}

func (tl *TaskList) Done(title string) (Task, error) {
	defer tl.mtx.Unlock()

	tl.mtx.Lock()

	if task, ok := tl.list[title]; ok {
		task.Completed()
		tl.list[title] = task

		return task, nil
	}

	return Task{}, ErrTaskNotFound
}

func (tl *TaskList) UnDone(title string) (Task, error) {
	defer tl.mtx.Unlock()

	tl.mtx.Lock()

	if task, ok := tl.list[title]; ok {
		task.UnCompleted()
		tl.list[title] = task

		return task, nil
	}

	return Task{}, ErrTaskNotFound
}

func (tl *TaskList) DeleteTask(title string) error {
	defer tl.mtx.Unlock()

	tl.mtx.Lock()

	if _, ok := tl.list[title]; ok {
		delete(tl.list, title)
		return nil
	}

	return ErrTaskNotFound
}
