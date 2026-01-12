package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"final/pkg/api"
	"final/pkg/db"
)

func main() {
	port := 7540
	if v := os.Getenv("TODO_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			port = p
		}
	}

	dbFile := "scheduler.db"
	if v := os.Getenv("TODO_DBFILE"); v != "" {
		dbFile = v
	}
	if err := db.Init(dbFile); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	api.Init()

	webDir := "web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	addr := ":" + strconv.Itoa(port)
	log.Fatal(http.ListenAndServe(addr, nil))
}
