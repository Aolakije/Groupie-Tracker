package main

import (
	"groupie-tracker/internal/platform"
	"log"
)

func main() {
	cfg, err := platform.FromEnv()
	if err != nil {
		log.Fatal(err) // exits with non-zero status; prints validation error
	}
	log.Printf("config: %s", cfg.String())
}
