package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"restapi/todo"
	"time"

	"github.com/gorilla/mux"
)

type HTTPHandlers struct {
	todoList *todo.List
}

func NewHTTPHandlers(todolist *todo.List) *HTTPHandlers{
	return &HTTPHandlers{
		todoList: todolist,
	}
}

func (h *HTTPHandlers) HandleCreateTask(w http.ResponseWriter, r *http.Request){
	var taskDTO TaskDTO
	err := json.NewDecoder(r.Body).Decode(&taskDTO)
	if err != nil{
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	err = taskDTO.ValidateForCreate()
	if err != nil{
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	todoTask := todo.NewTask(taskDTO.Title, taskDTO.Description)
	err = h.todoList.AddTask(todoTask)
	if err != nil{
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		if errors.Is(err, todo.ErrTaskAlreadyExist){
			http.Error(w, errDTO.ToString(), http.StatusConflict)
		} else{
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	b, err := json.MarshalIndent(todoTask, "", "    ")
	if err != nil{
		panic(err)
	}

	w.WriteHeader(http.StatusCreated)
	_, err = w.Write(b)
	if err != nil{
		fmt.Println("Failed to write HTTP-response ", err)
		return
	}

}

func (h *HTTPHandlers) HandleGetTask(w http.ResponseWriter, r *http.Request){
	title := mux.Vars(r)["title"]
	
	task, err := h.todoList.GetTask(title)
	if err != nil{
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		if errors.Is(err, todo.ErrTaskNotFound){
			http.Error(w, errDTO.ToString(), http.StatusNotFound)

		} else{
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	b, err := json.MarshalIndent(task, "", "    ")
	if err != nil{
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	_, err = w.Write(b)
	if err != nil{
		fmt.Println("Failed to write HTTP-response: ", err)
		return
	}

}

func (h *HTTPHandlers) HandleGetAllTasks(w http.ResponseWriter, r *http.Request){
	tasks := h.todoList.ListTasks()

	b, err := json.MarshalIndent(tasks, "", "    ")
	if err != nil{
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	_, err = w.Write(b)
	if err != nil{
		fmt.Println("Failed to write HTTP-response: ", err)
		return
	}
}

func (h *HTTPHandlers) HandleGetAllUncompletedTasks(w http.ResponseWriter, r *http.Request){
	uncompletedTasks := h.todoList.ListUnCompletedTasks()

	b, err := json.MarshalIndent(uncompletedTasks, "", "    ")
	if err != nil{
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	_, err = w.Write(b)
	if err != nil{
		fmt.Println("Failed to writew HTTP-response: ", err)
		return
	}
}

func (h *HTTPHandlers) HandleCompleteTask(w http.ResponseWriter, r *http.Request){
	var completeDTO CompleteTaskDTO
	if err := json.NewDecoder(r.Body).Decode(&completeDTO); err != nil{
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	title := mux.Vars(r)["title"]

	var (
		changedTask todo.Task
		err error
	)

	if completeDTO.Complete{
		changedTask, err = h.todoList.CompleteTask(title) 
	} else{
		changedTask, err = h.todoList.UncompleteTask(title)
	}

	if err != nil{
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		if errors.Is(err, todo.ErrTaskNotFound){
			http.Error(w, errDTO.ToString(), http.StatusNotFound)

		} else{
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

	return
	}

	b, err := json.MarshalIndent(changedTask, "", "    ")
	if err != nil{
		panic(err)
	}	

	_, err = w.Write(b)
	if err != nil{
		fmt.Println("Failed to write HTTP-response", err)
		return
	}
}

func (h *HTTPHandlers) HandleDeleteTask(w http.ResponseWriter, r *http.Request){
	title := mux.Vars(r)["title"]

	err := h.todoList.DeleteTask(title)
	if err != nil{
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}
		if errors.Is(err, todo.ErrTaskNotFound){
			http.Error(w, errDTO.ToString(), http.StatusNotFound)

		} else{
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		
		return
	}

	w.WriteHeader(http.StatusNoContent)
}