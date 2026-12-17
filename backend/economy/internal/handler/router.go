package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo, h *EconomyHandler) {
	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"service": "economy", "status": "ok"})
	})

	e.GET("/api/economy/news", h.ListNews)
	e.GET("/api/board/posts", h.ListBoardPosts)
	e.POST("/api/board/posts", h.CreateBoardPost)

	e.POST("/internal/economy/batch/run", h.RunBatch)
}
