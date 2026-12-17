package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github/t-takamichi/fintech-game/backend/account/internal/client"
	"github/t-takamichi/fintech-game/backend/account/internal/db"
	"github/t-takamichi/fintech-game/backend/account/internal/handler"
	"github/t-takamichi/fintech-game/backend/account/internal/repository"
	"github/t-takamichi/fintech-game/backend/account/internal/service"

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

	stockURL := os.Getenv("STOCK_API_URL")
	if stockURL == "" {
		stockURL = "http://localhost:8082"
	}

	repo := repository.NewPlayerRepository(gdb)
	bankClient := client.NewHTTPBankClient(bankURL)
	svc := service.NewAccountService(repo, bankClient, client.NewHTTPStockClient(stockURL))
	h := handler.NewAccountHandler(svc)

	handler.RegisterRoutes(e, h)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	if err := e.Start(":" + port); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("failed to start server", "error", err)
	}
}
