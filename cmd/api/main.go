package main

import (
	"fmt"
	"log"
	"net/http"

	config "qwam/configs"
)

func main() {
	cfg := config.LoadConfig()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello!")
	})

	log.Printf("server started on :%s", cfg.ServerPort)
	if err := http.ListenAndServe(":"+cfg.ServerPort, mux); err != nil {
		log.Fatal(err)
	}
}
