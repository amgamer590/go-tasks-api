package main

import (
	"encoding/json"

	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type List struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var (
	mu     = &sync.Mutex{}
	tasks  = make(map[int]List)
	nextId = 1
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", getTasks)
	mux.HandleFunc("GET /tasks/{id}", getTask)
	mux.HandleFunc("POST /tasks", addTask)
	mux.HandleFunc("PUT /tasks/{id}", updateList)
	mux.HandleFunc("DELETE /tasks/{id}", deletTask)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}

// Get
func getTasks(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(&tasks)
}

// get id
func getTask(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	task, ok := tasks[id]
	if !ok {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)

}

// post
func addTask(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	var task List
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {

		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	task.Id = nextId
	nextId++
	tasks[task.Id] = task
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)

}
func updateList(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if _, exist := tasks[id]; !exist {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	var updated List
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	updated.Id = id
	tasks[id] = updated

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)

}
func deletTask(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if _, ok := tasks[id]; !ok {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}
	delete(tasks, id)
	w.WriteHeader(http.StatusNoContent)
}
