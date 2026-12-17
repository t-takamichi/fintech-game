package handler

import (
	"errors"
	"net/http"

	"github/t-takamichi/fintech-game/backend/stock/internal/domain"
	"github/t-takamichi/fintech-game/backend/stock/internal/service"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type StockHandler struct {
	svc service.StockService
}

func NewStockHandler(svc service.StockService) *StockHandler {
	return &StockHandler{svc: svc}
}

func (h *StockHandler) ListStocks(c echo.Context) error {
	stocks, err := h.svc.ListStocks(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, stocks)
}

func (h *StockHandler) GetStockDetail(c echo.Context) error {
	code := c.Param("code")
	detail, err := h.svc.GetStockDetail(c.Request().Context(), code)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, detail)
}

func (h *StockHandler) GetPortfolio(c echo.Context) error {
	subjectID := c.Param("subject_id")
	if subjectID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "subject_id is required"})
	}
	portfolio, err := h.svc.GetPortfolio(c.Request().Context(), subjectID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, portfolio)
}

type tradeRequest struct {
	SubjectID      string `json:"subject_id"`
	StockCode      string `json:"stock_code"`
	Quantity       int64  `json:"quantity"`
	IdempotencyKey string `json:"idempotency_key"`
}

func (h *StockHandler) BuyStock(c echo.Context) error {
	return h.handleTrade(c, true)
}

func (h *StockHandler) SellStock(c echo.Context) error {
	return h.handleTrade(c, false)
}

func (h *StockHandler) handleTrade(c echo.Context, isBuy bool) error {
	var req tradeRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	var idempKey *uuid.UUID
	if req.IdempotencyKey != "" {
		parsed, err := uuid.Parse(req.IdempotencyKey)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid idempotency_key"})
		}
		idempKey = &parsed
	}

	var (
		res *domain.TradeResult
		err error
	)
	if isBuy {
		res, err = h.svc.BuyStock(c.Request().Context(), req.SubjectID, req.StockCode, req.Quantity, idempKey)
	} else {
		res, err = h.svc.SellStock(c.Request().Context(), req.SubjectID, req.StockCode, req.Quantity, idempKey)
	}

	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		case errors.Is(err, service.ErrNotFound):
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		case errors.Is(err, service.ErrAccountFrozen):
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		case errors.Is(err, service.ErrInsufficientBalance), errors.Is(err, service.ErrInsufficientShares):
			return c.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	}
	return c.JSON(http.StatusOK, res)
}

func (h *StockHandler) ConsumePendingOrders(c echo.Context) error {
	summaries, err := h.svc.ConsumePendingOrders(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, summaries)
}

func (h *StockHandler) UpdatePrices(c echo.Context) error {
	var items []domain.PriceUpdateItem
	if err := c.Bind(&items); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	updated, err := h.svc.UpdatePrices(c.Request().Context(), items)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, updated)
}

func (h *StockHandler) LiquidateAccount(c echo.Context) error {
	subjectID := c.Param("subject_id")
	if subjectID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "subject_id is required"})
	}
	res, err := h.svc.LiquidateAccount(c.Request().Context(), subjectID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, res)
}

func (h *StockHandler) LiquidateAll(c echo.Context) error {
	res, err := h.svc.LiquidateAll(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, res)
}

func (h *StockHandler) ResetHoldings(c echo.Context) error {
	subjectID := c.Param("subject_id")
	if subjectID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "subject_id is required"})
	}
	if err := h.svc.ResetHoldings(c.Request().Context(), subjectID); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "holdings reset"})
}
