package server

import (
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/plinphon/officer-form-backend/internal/api/form"
	"github.com/plinphon/officer-form-backend/internal/auth"
	"github.com/plinphon/officer-form-backend/internal/middleware"

	"go.mongodb.org/mongo-driver/mongo"
)

func RunServer(usersCol, refreshTokenCol, formsCol *mongo.Collection, jwtSecret string) {

	// --- Auth setup ---
	authRepo := auth.NewRepository(usersCol, refreshTokenCol)
	authService := auth.NewService(authRepo, jwtSecret, 15*time.Minute)
	authHandler := auth.NewHandler(authService)

	// --- Form setup ---
	formRepo := form.NewRepository(formsCol)
	formService := form.NewService(formRepo)
	formHandler := form.NewHandler(formService)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // frontend URL
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// --- Auth routes ---
	authRoutes := r.Group("/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
		authRoutes.GET("/me", middleware.JWTMiddleware(jwtSecret), authHandler.Me)
		authRoutes.POST("/refresh", authHandler.Refresh)
	}

	// --- Form routes (protected by JWT) ---
	apiRoutes := r.Group("/api")
	formRoutes := apiRoutes.Group("/form")
	formRoutes.Use(middleware.JWTMiddleware(jwtSecret))
	{
		formRoutes.POST("", formHandler.SubmitForm)
		formRoutes.GET("", formHandler.GetFormsByUser)
		formRoutes.GET("/:formID", formHandler.GetForm)
		formRoutes.PUT("/:id", formHandler.UpdateForm)
	}

	log.Println("Server running at http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
