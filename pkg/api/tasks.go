package api

import (
	"net/http"

	"go-final/pkg/db"
)

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}
	writeJson(w, map[string]any{"tasks": tasks})
}
