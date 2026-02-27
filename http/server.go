package httpS

import (
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewServer(httpHandler *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandler,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()

	router.Path("/tasks").Methods("POST").HandlerFunc(s.httpHandlers.CreateTaskHandler)
	router.Path("/tasks/{title}").Methods("GET").HandlerFunc(s.httpHandlers.GetTaskHandler)
	router.Path("/tasks").Methods("GET").Queries("isDone", "false").HandlerFunc(s.httpHandlers.GetUncompletedTasksHendler)
	router.Path("/tasks").Methods("GET").HandlerFunc(s.httpHandlers.GetAllTasksHandler)
	router.Path("/tasks/{title}").Methods("PATCH").HandlerFunc(s.httpHandlers.ChangeStatusOfCompleteTaskHandler)
	router.Path("/tasks/{title}").Methods("DELETE").HandlerFunc(s.httpHandlers.DeleteTaskHandler)

	err := http.ListenAndServe(":9091", router)
	return err
}
