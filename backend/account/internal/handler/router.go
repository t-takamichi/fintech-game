package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo, h *AccountHandler) {
	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"service": "account", "status": "ok"})
	})

	api := e.Group("/api/account")
	api.POST("/register", h.Register)
	api.POST("/login", h.Login)
	api.GET("/:subject_id", h.GetProfile)
	api.POST("/:subject_id/replay", h.Replay)

	internal := e.Group("/internal/account")
	internal.POST("/:subject_id/advance-cycle", h.AdvanceCycle)
	internal.POST("/batch/advance-cycle", h.SyncAllActiveCycles)
}
