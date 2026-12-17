package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github/t-takamichi/fintech-game/backend/economy/internal/ai"
	"github/t-takamichi/fintech-game/backend/economy/internal/client"
	"github/t-takamichi/fintech-game/backend/economy/internal/db"
	"github/t-takamichi/fintech-game/backend/economy/internal/handler"
	"github/t-takamichi/fintech-game/backend/economy/internal/repository"
	"github/t-takamichi/fintech-game/backend/economy/internal/service"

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

	stockURL := getenvDefault("STOCK_API_URL", "http://localhost:8082")
	bankURL := getenvDefault("BANK_API_URL", "http://localhost:8080")
	accountURL := getenvDefault("ACCOUNT_API_URL", "http://localhost:8081")

	repo := repository.NewEconomyRepository(gdb)
	analyzer := ai.NewTrendAnalyzer(os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODEL"))
	stockClient := client.NewHTTPStockClient(stockURL)
	bankClient := client.NewHTTPBankClient(bankURL)
	accountClient := client.NewHTTPAccountClient(accountURL)

	svc := service.NewEconomyService(repo, analyzer, stockClient, bankClient, accountClient)
	h := handler.NewEconomyHandler(svc)

	handler.RegisterRoutes(e, h)

	if hoursStr := os.Getenv("ECONOMY_BATCH_INTERVAL_HOURS"); hoursStr != "" {
		if hours, err := strconv.Atoi(hoursStr); err == nil && hours > 0 {
			go startScheduler(svc, time.Duration(hours)*time.Hour)
		}
	}

	port := getenvDefault("PORT", "8083")
	if err := e.Start(":" + port); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("failed to start server", "error", err)
	}
}

func startScheduler(svc service.EconomyService, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		if _, err := svc.RunBatch(ctx, false); err != nil {
			slog.Error("scheduled economy batch failed", "error", err)
		}
		cancel()
	}
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
