package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github/t-takamichi/fintech-game/backend/stock/internal/client"
	"github/t-takamichi/fintech-game/backend/stock/internal/db"
	"github/t-takamichi/fintech-game/backend/stock/internal/handler"
	"github/t-takamichi/fintech-game/backend/stock/internal/repository"
	"github/t-takamichi/fintech-game/backend/stock/internal/service"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.RequestLogger())
	e.Use(middleware.CORS())

	gdb, err := db.InitDBFromEnv()
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		return
	}

	bankURL := os.Getenv("BANK_API_URL")
	if bankURL == "" {
		bankURL = "http://localhost:8080"
	}

	repo := repository.NewStockRepository(gdb)
	bankClient := client.NewHTTPBankClient(bankURL)
	svc := service.NewStockService(repo, bankClient, gdb)
	h := handler.NewStockHandler(svc)

	handler.RegisterRoutes(e, h)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	if err := e.Start(":" + port); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("failed to start server", "error", err)
	}
}
