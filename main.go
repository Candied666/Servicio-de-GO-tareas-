package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

type Tarea struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var tareas []Tarea
var nextID = 1

func main() {
	router := mux.NewRouter()

	router.HandleFunc("/tareas", GetTareas).Methods("GET")
	router.HandleFunc("/tareas", CreateTarea).Methods("POST")

	router.HandleFunc("/tareas/{id}", GetTarea).Methods("GET")
	router.HandleFunc("/tareas/{id}", UpdateTarea).Methods("PUT")
	router.HandleFunc("/tareas/{id}", DeleteTarea).Methods("DELETE")

	router.HandleFunc("/tareas/search", SearchTareas).Methods("GET")
	router.HandleFunc("/tareas/filter", FilterTareas).Methods("GET")

	log.Println("Servidor iniciado en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}

func GetTareas(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tareas)
}

func CreateTarea(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var nuevaTarea Tarea
	_ = json.NewDecoder(r.Body).Decode(&nuevaTarea)

	nuevaTarea.ID = nextID
	nextID++
	tareas = append(tareas, nuevaTarea)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(nuevaTarea)
}

func GetTarea(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for _, item := range tareas {
		if item.ID == id {
			json.NewEncoder(w).Encode(item)
			return
		}
	}
	http.Error(w, "Tarea no encontrada", http.StatusNotFound)
}

func UpdateTarea(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for index, item := range tareas {
		if item.ID == id {
			tareas = append(tareas[:index], tareas[index+1:]...)
			var tareaActualizada Tarea
			_ = json.NewDecoder(r.Body).Decode(&tareaActualizada)
			tareaActualizada.ID = id
			tareas = append(tareas, tareaActualizada)
			json.NewEncoder(w).Encode(tareaActualizada)
			return
		}
	}
	http.Error(w, "Tarea no encontrada", http.StatusNotFound)
}

func DeleteTarea(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for index, item := range tareas {
		if item.ID == id {
			tareas = append(tareas[:index], tareas[index+1:]...)
			json.NewEncoder(w).Encode(map[string]string{"mensaje": "Tarea eliminada"})
			return
		}
	}
	http.Error(w, "Tarea no encontrada", http.StatusNotFound)
}

func SearchTareas(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	titleQuery := r.URL.Query().Get("title")

	if titleQuery == "" {
		http.Error(w, "Parámetro 'title' es requerido", http.StatusBadRequest)
		return
	}
	var resultados []Tarea
	for _, item := range tareas {
		if strings.Contains(strings.ToLower(item.Title), strings.ToLower(titleQuery)) {
			resultados = append(resultados, item)
		}
	}

	if resultados == nil {
		resultados = []Tarea{}
	}

	json.NewEncoder(w).Encode(resultados)
}

func FilterTareas(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	doneQuery := r.URL.Query().Get("done")
	if doneQuery == "" {
		http.Error(w, "Parámetro 'done' es requerido", http.StatusBadRequest)
		return
	}
	Done, err := strconv.ParseBool(doneQuery)
	if err != nil {
		http.Error(w, "Parámetro 'done' inválido", http.StatusBadRequest)
		return
	}
	var resultados []Tarea
	for _, item := range tareas {
		if item.Done == Done {
			resultados = append(resultados, item)
		}
	}
	if resultados == nil {
		resultados = []Tarea{}
	}
	json.NewEncoder(w).Encode(resultados)
}
