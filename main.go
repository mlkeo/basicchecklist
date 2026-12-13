package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

var nextID = 1

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var todos = []Todo{}

func todo(w http.ResponseWriter, req *http.Request) {
	switch req.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		toDisplay, _ := json.Marshal(todos)
		fmt.Fprintf(w, "%s", toDisplay)

	case http.MethodPost:
		defer req.Body.Close()
		var item Todo
		bodyInBytes, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, "Bad status request", http.StatusBadRequest)
			return
		}
		if err := json.Unmarshal(bodyInBytes, &item); err != nil {
			http.Error(w, "Bad status request", http.StatusBadRequest)
			return
		}
		item.ID = nextID
		nextID++
		todos = append(todos, item)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		newItem, _ := json.Marshal(item)
		fmt.Fprintf(w, "%s", newItem)

	case http.MethodDelete:
		var wasFound bool
		id := strings.TrimPrefix(req.URL.Path, "/todo/")
		newID, err := strconv.Atoi(id)
		if err != nil {
			http.Error(w, "Bad status request", http.StatusBadRequest)
			return
		}
		for i := range todos {
			if todos[i].ID == newID {
				wasFound = true
				deleted := todos[i]
				todos = append(todos[:i], todos[i+1:]...)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				toDisplay, _ := json.Marshal(deleted)
				fmt.Fprintf(w, "%s", toDisplay)
				break
			}
		}
		if !wasFound {
			http.Error(w, "The ID was not found", http.StatusNotFound)
		}

	default:
		http.Error(w, "That method is not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {

	http.HandleFunc("/todo/", todo)
	http.ListenAndServe(":8090", nil)
	fmt.Println("hi")
}
