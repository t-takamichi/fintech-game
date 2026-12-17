package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github/t-takamichi/fintech-game/backend/economy/internal/service"

	"github.com/labstack/echo/v4"
)

type EconomyHandler struct {
	svc service.EconomyService
}

func NewEconomyHandler(svc service.EconomyService) *EconomyHandler {
	return &EconomyHandler{svc: svc}
}

type runBatchRequest struct {
	ForceLiquidate bool `json:"force_liquidate"`
}

func (h *EconomyHandler) RunBatch(c echo.Context) error {
	var req runBatchRequest
	_ = c.Bind(&req)

	res, err := h.svc.RunBatch(c.Request().Context(), req.ForceLiquidate)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, res)
}

func (h *EconomyHandler) ListNews(c echo.Context) error {
	limit := 20
	if l := c.QueryParam("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	news, err := h.svc.ListNews(c.Request().Context(), limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, news)
}

func (h *EconomyHandler) ListBoardPosts(c echo.Context) error {
	limit := 50
	if l := c.QueryParam("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	posts, err := h.svc.ListBoardPosts(c.Request().Context(), limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, posts)
}

type createPostRequest struct {
	AuthorName string `json:"author_name"`
	StockCode  string `json:"stock_code"`
	Content    string `json:"content"`
}

func (h *EconomyHandler) CreateBoardPost(c echo.Context) error {
	var req createPostRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	post, err := h.svc.CreateBoardPost(c.Request().Context(), req.AuthorName, req.StockCode, req.Content)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, post)
}
