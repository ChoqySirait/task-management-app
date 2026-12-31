package routes

import (
	"task-management-backend/chatbot"
	"task-management-backend/config"
	"task-management-backend/handlers"
	"task-management-backend/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg config.Config) *gin.Engine {
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{cfg.FrontendURL},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))

	healthHandler := &handlers.HealthHandler{DB: db}
	authHandler := &handlers.AuthHandler{DB: db, JWTSecret: cfg.JWTSecret}
	userHandler := &handlers.UserHandler{DB: db}
	taskHandler := &handlers.TaskHandler{DB: db}
	chatService := chatbot.NewService(db, cfg.GeminiAPIKey, cfg.GeminiModel)
	chatHandler := &handlers.ChatHandler{Service: chatService}

	router.GET("/health", healthHandler.Check)
	router.POST("/auth/login", authHandler.Login)

	protected := router.Group("/")
	protected.Use(middleware.AuthRequired(cfg.JWTSecret))
	{
		protected.GET("/users", userHandler.List)

		protected.GET("/tasks", taskHandler.List)
		protected.GET("/tasks/:id", taskHandler.GetByID)
		protected.POST("/tasks", taskHandler.Create)
		protected.PUT("/tasks/:id", taskHandler.Update)
		protected.PATCH("/tasks/:id/status", taskHandler.UpdateStatus)
		protected.DELETE("/tasks/:id", taskHandler.Delete)

		protected.POST("/chat", chatHandler.Ask)
	}

	return router
}
