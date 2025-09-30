package main

import (
	"log"

	"github.com/example/ai-go-template/internal/app"
)

func main() {
	runner := app.NewRunner()
	if err := runner.Execute(); err != nil {
		log.Fatal(err)
	}
}
