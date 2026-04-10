package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/brunogonzaga/ebanx-api/handler"
	"github.com/brunogonzaga/ebanx-api/service"
	"github.com/brunogonzaga/ebanx-api/store"
)

func main() {
	s := store.NewMemoryStore()
	svc := service.NewAccountService(s)
	h := handler.NewHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /reset", h.HandleReset)
	mux.HandleFunc("GET /balance", h.HandleBalance)
	mux.HandleFunc("POST /event", h.HandleEvent)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server running on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
