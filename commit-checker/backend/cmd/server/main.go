package main

import (
	"log"
	"os"

	"commit-guardian/backend/internal/database"
	"commit-guardian/backend/internal/handlers"
	"commit-guardian/backend/internal/services"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// 🎯 .env ファイルをルートから読み込む
	if err := godotenv.Load(); err != nil {
		// cmd/server 配下から見た親ディレクトリの .env も試す
		_ = godotenv.Load("../../.env")
	}

	// DB初期化
	database.InitDB()

	// AIサービス初期化
	aiService := services.NewAIService()

	// ハンドラー初期化
	statusHandler := handlers.NewStatusHandler()
	webhookHandler := handlers.NewWebhookHandler(aiService)

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	e.GET("/api/status", statusHandler.GetStatus)
	e.POST("/api/personality", statusHandler.UpdatePersonality)
	e.POST("/api/affection/reset", statusHandler.ResetAffectionScore)
	e.POST("/api/webhook", webhookHandler.HandleGitHubWebhook)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	e.Logger.Fatal(e.Start(":" + port))
}