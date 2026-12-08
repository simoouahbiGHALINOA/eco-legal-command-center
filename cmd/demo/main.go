package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-legal-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "filing", Priority: 5},
		{ID: "secondary", Action: "filing", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Legal operations: %v\n", result.Accepted)
}
