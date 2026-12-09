// Servicio web de tareas (CRUD) en Go usando gorilla/mux.
// Incluye el reto: búsqueda por título y filtrado por estado (done).
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/mux"
)

// Task representa una tarea.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Almacenamiento en memoria protegido con mutex seguro para concurrencia
var (
	tasks  = []Task{}
	nextID = 1
	mu     sync.Mutex
)

//Funciones auxiliares

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// getID obtiene el parámetro {id} de la ruta y lo convierte a entero.
func getID(r *http.Request) (int, error) {
	return strconv.Atoi(mux.Vars(r)["id"])
}

//  1. Servicio web básico (CRUD)

// POST /tasks -> Crear una tarea
func createTask(w http.ResponseWriter, r *http.Request) {
	var t Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if strings.TrimSpace(t.Title) == "" {
		writeError(w, http.StatusBadRequest, "el título es obligatorio")
		return
	}

	mu.Lock()
	t.ID = nextID
	nextID++
	tasks = append(tasks, t)
	mu.Unlock()

	writeJSON(w, http.StatusCreated, t)
}

// GET /tasks -> Obtener todas las tareas
func getTasks(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	writeJSON(w, http.StatusOK, tasks)
}

// GET /tasks/{id} -> Obtener una tarea por ID
func getTask(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for _, t := range tasks {
		if t.ID == id {
			writeJSON(w, http.StatusOK, t)
			return
		}
	}
	writeError(w, http.StatusNotFound, "tarea no encontrada")
}

// PUT /tasks/{id} -> Actualizar una tarea por ID
func updateTask(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	var datos Task
	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if strings.TrimSpace(datos.Title) == "" {
		writeError(w, http.StatusBadRequest, "el título es obligatorio")
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Title = datos.Title
			tasks[i].Done = datos.Done
			writeJSON(w, http.StatusOK, tasks[i])
			return
		}
	}
	writeError(w, http.StatusNotFound, "tarea no encontrada")
}

// DELETE /tasks/{id} -> Eliminar una tarea por ID
func deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := getID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ID inválido")
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for i, t := range tasks {
		if t.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			writeJSON(w, http.StatusOK, map[string]string{"mensaje": "tarea eliminada"})
			return
		}
	}
	writeError(w, http.StatusNotFound, "tarea no encontrada")
}

//  2. Reto: extensión del servicio

// GET /tasks/search?title=palabraClave -> Buscar por texto en el título
func searchTasks(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(r.URL.Query().Get("title"))
	if q == "" {
		writeError(w, http.StatusBadRequest, "falta el parámetro 'title'")
		return
	}

	mu.Lock()
	defer mu.Unlock()
	resultado := []Task{}
	for _, t := range tasks {
		if strings.Contains(strings.ToLower(t.Title), q) {
			resultado = append(resultado, t)
		}
	}
	writeJSON(w, http.StatusOK, resultado)
}

// GET /tasks/filter?done=true -> Filtrar por estado
func filterTasks(w http.ResponseWriter, r *http.Request) {
	done, err := strconv.ParseBool(r.URL.Query().Get("done"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "el parámetro 'done' debe ser true o false")
		return
	}

	mu.Lock()
	defer mu.Unlock()
	resultado := []Task{}
	for _, t := range tasks {
		if t.Done == done {
			resultado = append(resultado, t)
		}
	}
	writeJSON(w, http.StatusOK, resultado)
}

// Rutas

func newRouter() *mux.Router {
	r := mux.NewRouter()

	// Las rutas /search y /filter van ANTES de /{id} para que no se confundan.
	r.HandleFunc("/tasks/search", searchTasks).Methods("GET")
	r.HandleFunc("/tasks/filter", filterTasks).Methods("GET")

	r.HandleFunc("/tasks", createTask).Methods("POST")
	r.HandleFunc("/tasks", getTasks).Methods("GET")
	r.HandleFunc("/tasks/{id:[0-9]+}", getTask).Methods("GET")
	r.HandleFunc("/tasks/{id:[0-9]+}", updateTask).Methods("PUT")
	r.HandleFunc("/tasks/{id:[0-9]+}", deleteTask).Methods("DELETE")

	return r
}

func main() {
	log.Println("Servidor escuchando en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", newRouter()))
}
