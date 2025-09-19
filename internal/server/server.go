package server

import (
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/plinphon/officer-form-backend/internal/auth"
	"github.com/plinphon/officer-form-backend/internal/middleware"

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

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // frontend URL
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/register", handler.Register)
		authRoutes.POST("/login", handler.Login)

		authRoutes.GET("/me", middleware.JWTMiddleware(jwtSecret), handler.Me)

		authRoutes.POST("/refresh", handler.Refresh)
	}

	log.Println("Server running at http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
