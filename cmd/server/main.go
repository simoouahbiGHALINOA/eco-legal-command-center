package main

import (
	"log"
	"net/http"
	"os"

	"github.com/simoouahbiGHALINOA/eco-legal-command-center/internal/commandcenter"
)

func main() {
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = ":8080"
	}
	log.Printf("legal command center listening on %s", address)
	log.Fatal(http.ListenAndServe(address, commandcenter.NewService().Handler()))
}
