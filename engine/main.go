package main

import (
	"log"

	"github.com/joho/godotenv"
)

func main() {
	//load .env file on program startup
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal(err)
	}

	Poll()
}
