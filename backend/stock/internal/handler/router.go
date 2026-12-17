package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo, h *StockHandler) {
	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"service": "stock", "status": "ok"})
	})

	api := e.Group("/api/stock")
	api.GET("/stocks", h.ListStocks)
	api.GET("/stocks/:code", h.GetStockDetail)
	api.GET("/portfolio/:subject_id", h.GetPortfolio)
	api.POST("/buy", h.BuyStock)
	api.POST("/sell", h.SellStock)

	internal := e.Group("/internal/stock")
	internal.POST("/orders/consume-pending", h.ConsumePendingOrders)
	internal.POST("/prices/update", h.UpdatePrices)
	internal.POST("/liquidate/:subject_id", h.LiquidateAccount)
	internal.POST("/holdings/reset/:subject_id", h.ResetHoldings)
	internal.POST("/liquidate-all", h.LiquidateAll)
}
