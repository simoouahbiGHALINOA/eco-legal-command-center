package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-legal-command-center/internal/commandcenter"
)

func main() {
	service := commandcenter.NewService()
	_, err := service.Intake(commandcenter.MatterIntake{
		ID: "MAT-2026-001", Client: "Northwind Ltd.", Type: "Commercial dispute",
		Jurisdiction: "CA", Assignee: "A. Lawyer", DueAt: time.Now().Add(10 * 24 * time.Hour),
		Complexity: 3,
	})
	if err != nil {
		log.Fatal(err)
	}
	output, err := json.MarshalIndent(service.Dashboard(), "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(output))
}
