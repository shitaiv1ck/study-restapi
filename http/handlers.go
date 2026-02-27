package httpS

import (
	"api/todo"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	todoList *todo.TaskList
}

func NewHTTPHandlers(todoList *todo.TaskList) *HTTPHandlers {
	return &HTTPHandlers{
		todoList: todoList,
	}
}

func (handler *HTTPHandlers) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var taskDto TaskDTO
	if err := json.NewDecoder(r.Body).Decode(&taskDto); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		response, _ := json.MarshalIndent(errDTO, "", "	")
		http.Error(w, string(response), http.StatusBadRequest)

		return
	}

	if err := taskDto.ValidateForCreate(); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		response, _ := json.MarshalIndent(errDTO, "", "	")
		http.Error(w, string(response), http.StatusBadRequest)
		return
	}

	task := todo.NewTask(taskDto.Title, taskDto.Description)

	if err := handler.todoList.Add(task); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		response, _ := json.Marshal(errDTO)
		if errors.Is(err, todo.ErrTaskAlredyExists) {
			http.Error(w, string(response), http.StatusConflict)
		} else {
			http.Error(w, string(response), http.StatusInternalServerError)
		}

		return
	}

	response, err := json.MarshalIndent(task, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(response)

}

func (handler *HTTPHandlers) GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	title := mux.Vars(r)["title"]

	task, err := handler.todoList.GetTask(title)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		response, _ := json.Marshal(errDTO)
		http.Error(w, string(response), http.StatusBadRequest)

		return
	}

	response, _ := json.Marshal(task)
	w.Write(response)

}

func (handler *HTTPHandlers) GetAllTasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	tasks := handler.todoList.GetAllTask()

	response, _ := json.Marshal(tasks)
	w.Write(response)
}

func (handler *HTTPHandlers) GetUncompletedTasksHendler(w http.ResponseWriter, r *http.Request) {
	uncompletedTasks := handler.todoList.GetUnfulfieldTasks()

	response, err := json.Marshal(uncompletedTasks)
	if err != nil {
		panic(err)
	}

	w.Write(response)
}

func (handler *HTTPHandlers) ChangeStatusOfCompleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]

	var completeTaskDto CompleteTaskDTO
	if err := json.NewDecoder(r.Body).Decode(&completeTaskDto); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		response, _ := json.MarshalIndent(errDTO, "", "    ")
		w.Write(response)
		return
	}

	_, err := handler.todoList.GetTask(title)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		response, _ := json.Marshal(errDTO)
		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(w, string(response), http.StatusBadRequest)
		} else {
			http.Error(w, string(response), http.StatusInternalServerError)
		}

		return
	}

	var (
		changedTask todo.Task
		errChange   error
	)

	if !completeTaskDto.IsDone {
		changedTask, errChange = handler.todoList.UnDone(title)
	} else {
		changedTask, errChange = handler.todoList.Done(title)
	}

	if errChange != nil {
		errDTO := ErrorDTO{
			Message: errChange.Error(),
			Time:    time.Now(),
		}

		response, _ := json.MarshalIndent(errDTO, "", "    ")
		http.Error(w, string(response), http.StatusBadRequest)
		return
	}

	response, _ := json.Marshal(changedTask)
	w.Write(response)
}

func (handler *HTTPHandlers) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	title := mux.Vars(r)["title"]

	task, err := handler.todoList.GetTask(title)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		response, _ := json.Marshal(errDTO)
		if errors.Is(err, todo.ErrTaskNotFound) {
			http.Error(w, string(response), http.StatusBadRequest)
		} else {
			http.Error(w, string(response), http.StatusInternalServerError)
		}

		return
	}

	handler.todoList.DeleteTask(title)

	response, _ := json.Marshal(task)
	w.WriteHeader(http.StatusNoContent)
	w.Write(response)
}
