package api

import (
	"net/http"

	"go-final/pkg/db"
)

const tasksLimit = 50

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	tasks, err := db.Tasks(tasksLimit)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJson(w, map[string]any{"tasks": tasks}, http.StatusOK)
}
