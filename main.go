package main

import (
	"log"

	"github.com/alanotonielgarciahernandez/twitter-idea/db"
	"github.com/alanotonielgarciahernandez/twitter-idea/handlers"
)

func main() {
	if db.CheckDBConnection() == 0 {
		log.Fatal("Without connection with DB")
		return
	}
	handlers.Managers()
}
