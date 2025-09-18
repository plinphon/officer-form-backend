package server

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/plinphon/officer-form-backend.git/internal/auth"
	"go.mongodb.org/mongo-driver/mongo"
)

func RunServer(usersCol, refreshTokenCol *mongo.Collection, jwtSecret string) {
	repo := auth.NewRepository(
		usersCol,
		refreshTokenCol,
	)
	service := auth.NewService(repo, jwtSecret, 15*time.Minute)
	handler := auth.NewHandler(service)

	r := gin.Default()

	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/register", handler.Register)
		authRoutes.POST("/login", handler.Login)
	}

	log.Println("Server running at http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
