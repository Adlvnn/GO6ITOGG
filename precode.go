package main

import (
	"encoding/json"
	"fmt"
	"net/http"
    "bytes"
	"github.com/go-chi/chi/v5"
)

// Task ...
type Task struct {
	ID           string   `json:"id"`
	Description  string   `json:"description"`
	Note         string   `json:"note"`
	Applications []string `json:"applications"`
}

var tasks = map[string]Task{
	"1": {
		ID:          "1",
		Description: "Сделать финальное задание темы REST API",
		Note:        "Если сегодня сделаю, то завтра будет свободный день. Ура!",
		Applications: []string{
			"VS Code",
			"Terminal",
			"git",
		},
	},
	"2": {
		ID:          "2",
		Description: "Протестировать финальное задание с помощью Postmen",
		Note:        "Лучше это делать в процессе разработки, каждый раз, когда запускаешь сервер и проверяешь хендлер",
		Applications: []string{
			"VS Code",
			"Terminal",
			"git",
			"Postman",
		},
	},
}

func Getfunk(w http.ResponseWriter, r *http.Request) { // Ниже напишите обработчики для каждого эндпоинта
    resp, err := json.Marshal(tasks)
    if err != nil {
		http.Error(w, err.Error(),http.StatusInternalServerError)
	    return
	}
	
    w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(resp)
}
func Postfunk(w http.ResponseWriter, r *http.Request) {
	var buf bytes.Buffer
	var tak Task
	_, err := buf.ReadFrom(r.Body)
	if err != nil{
		http.Error(w,err.Error(),http.StatusBadRequest)
		return
	}
    err = json.Unmarshal(buf.Bytes(), &tak)
	if err != nil {
		http.Error(w,err.Error(),http.StatusBadRequest)
	    return
	}
	tasks[tak.ID] = tak

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
}
func Getfunkid(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	tak, ok := tasks[id]
    if !ok {
        http.Error(w, "netu", http.StatusBadRequest)
	    return
	}
	resp, err := json.Marshal(tak)
	if err!=nil {
        http.Error(w,err.Error(),http.StatusBadRequest)
	    return
	}
	w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    w.Write(resp)
}
func GetfunkDeleteid(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, ok := tasks[id]; !ok {
        http.Error(w, "netu", http.StatusBadRequest)
        return
    }

    delete(tasks, id)    
    w.WriteHeader(http.StatusOK)
}
func main() {
	r := chi.NewRouter()

	r.Get("/tasks", Getfunk)/// здесь регистрируйте ваши обработчики
	r.Post("/tasks", Postfunk)
    r.Get("/tasks/{id}", Getfunkid)
	r.Delete("/tasks/{id}", GetfunkDeleteid)
	if err := http.ListenAndServe(":8080", r); err != nil {
		fmt.Printf("Ошибка при запуске сервера: %s", err.Error())
		return
	}
}
