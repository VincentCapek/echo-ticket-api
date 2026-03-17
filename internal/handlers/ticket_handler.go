package handlers

import (
	"echo-ticket-api/internal/models"
	"echo-ticket-api/internal/store"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type TicketHandler struct {
	store *store.MemoryStore
}

func NewTicketHandler(store *store.MemoryStore) *TicketHandler {
	return &TicketHandler{store: store}
}

func (h *TicketHandler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *TicketHandler) List(c echo.Context) error {
	status := c.QueryParam("status")
	priority := c.QueryParam("priority")

	tickets := h.store.List(status, priority)

	return c.JSON(http.StatusOK, map[string]any{
		"count": len(tickets),
		"data": tickets,
	})
}

func (h *TicketHandler) GetByID(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	ticket, ok := h.store.Get(id)
	if !ok {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "ticket not found"})
	}

	return c.JSON(http.StatusOK, map[string]any{
		"data": ticket,
	})
}

func (h *TicketHandler) Create(c echo.Context) error {
	var input models.CreateTicketInput

	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := c.Validate(&input); err != nil {
		return err
	}

	ticket := h.store.Create(input)

	return c.JSON(http.StatusCreated, map[string]any{
		"message": "ticket created",
		"data":    ticket,
	})
}

func (h *TicketHandler) Update(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	var input models.UpdateTicketInput

	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := c.Validate(&input); err != nil {
		return err
	}

	ticket, ok := h.store.Update(id, input)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "ticket not found")
	}

	return c.JSON(http.StatusOK, map[string]any{
		"message": "ticket updated",
		"data":    ticket,
	})
}

func (h *TicketHandler) UpdateStatus(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	var input models.UpdateStatusInput

	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := c.Validate(&input); err != nil {
		return err
	}

	ticket, ok := h.store.UpdateStatus(id, input.Status)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "ticket not found")
	}

	return c.JSON(http.StatusOK, map[string]any{
		"message": "ticket status updated",
		"data":    ticket,
	})
}

func (h *TicketHandler) Delete(c echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	ok := h.store.Delete(id)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "ticket not found")
	}

	return c.NoContent(http.StatusNoContent)
}

func parseID(c echo.Context) (int, error) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return 0, echo.NewHTTPError(http.StatusBadRequest, "invalid ticket id")
	}
	return id, nil
}