package main

import (
	"log"
	"net/http"
	"os"

	"go-final/pkg/api"
	"go-final/pkg/db"
)

func main() {
	dbFile := "scheduler.db"
	if f := os.Getenv("TODO_DBFILE"); f != "" {
		dbFile = f
	}
	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	port := "7540"
	if p := os.Getenv("TODO_PORT"); p != "" {
		port = p
	}

	api.Init()
	http.Handle("/", http.FileServer(http.Dir("./web")))

	log.Println("сервер запущен на порту", port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
