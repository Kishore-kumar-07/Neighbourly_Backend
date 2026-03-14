package main

import (
	"fmt"
	"os"
	"github.com/Kishore-kumar-07/neighbourly/backend/routes"
	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}
	fmt.Println("Environment variables loaded successfully")
}

func main() {
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")

	if host == "" {
		host = "0.0.0.0" // Default
	}
	if port == "" {
		port = "8080" // Default
	}

	r := routes.SetupRouter()
	address := fmt.Sprintf("%s:%s", host, port)
	fmt.Println("Server running at", address)
	r.Run(address)
}
