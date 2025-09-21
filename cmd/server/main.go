package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/plinphon/officer-form-backend/internal/db"
	"github.com/plinphon/officer-form-backend/internal/server"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Connect to MongoDB
	client, database := db.ConnectMongo()
	defer func() {
		if err := client.Disconnect(nil); err != nil {
			log.Fatal("Failed to disconnect MongoDB:", err)
		}
	}()

	usersCol := database.Collection("users")
	refreshTokensCol := database.Collection("refresh_tokens")

	formsCol := database.Collection("forms")

	jwtSecret := os.Getenv("JWT_SECRET")

	server.RunServer(usersCol, refreshTokensCol, formsCol, jwtSecret)
}
