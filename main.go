package main

import (
	"TzGolangJune/internal/database"
	"TzGolangJune/internal/handlers"
	"TzGolangJune/internal/repository"
	"TzGolangJune/internal/service"
	"github.com/gin-gonic/gin"
	"log/slog"
	"os"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	database.Connect()
	database.Migrate()

	db := database.GetDB()

	walletRepos := repository.NewRepository(db)
	walletService := service.NewService(walletRepos)
	walletHandler := handlers.NewHandler(walletService)

	router := gin.Default()

	router.POST("/api/v1/wallet", walletHandler.CreateOperation)
	router.GET("/api/v1/wallets/:uuid", walletHandler.GetBalance)

	slog.Info("Сервер запущен на http://localhost:8080")
	router.Run(":8080")

}
