package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"wilayahid/internal/api/response"
	"wilayahid/internal/drivers"
	"wilayahid/internal/services"
)

type Handler struct {
	service *services.Service
}

func New(service *services.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Provinces(c *fiber.Ctx) error {
	items, err := h.service.Provinces(c.Context())
	if err != nil {
		return response.Internal(c, err.Error())
	}
	return response.JSON(c, fiber.StatusOK, items)
}

func (h *Handler) Regencies(c *fiber.Ctx) error {
	id := c.Params("id")
	items, err := h.service.Regencies(c.Context(), id)
	if err != nil {
		return response.Internal(c, err.Error())
	}
	return response.JSON(c, fiber.StatusOK, items)
}

func (h *Handler) Districts(c *fiber.Ctx) error {
	id := c.Params("id")
	items, err := h.service.Districts(c.Context(), id)
	if err != nil {
		return response.Internal(c, err.Error())
	}
	return response.JSON(c, fiber.StatusOK, items)
}

func (h *Handler) Villages(c *fiber.Ctx) error {
	id := c.Params("id")
	items, err := h.service.Villages(c.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return response.NotFound(c, err.Error())
		}
		return response.Internal(c, err.Error())
	}
	return response.JSON(c, fiber.StatusOK, items)
}

func (h *Handler) Search(c *fiber.Ctx) error {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		return response.BadRequest(c, "query parameter q is required")
	}

	limit := parseIntDefault(c.Query("limit"), 20)
	offset := parseIntDefault(c.Query("offset"), 0)

	items, err := h.service.Search(c.Context(), query, drivers.SearchOptions{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return response.Internal(c, err.Error())
	}
	return response.JSON(c, fiber.StatusOK, items)
}

func (h *Handler) Version(c *fiber.Ctx) error {
	meta, err := h.service.Version(c.Context())
	if err != nil {
		return response.Internal(c, err.Error())
	}
	return response.JSON(c, fiber.StatusOK, meta)
}

func (h *Handler) Tree(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Query("id"))
	depth := parseIntDefault(c.Query("depth"), 1)

	items, err := h.service.Tree(c.Context(), id, depth)
	if err != nil {
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "invalid") {
			return response.NotFound(c, err.Error())
		}
		return response.Internal(c, err.Error())
	}
	return response.JSON(c, fiber.StatusOK, items)
}

func (h *Handler) Ancestors(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Query("id"))
	if id == "" {
		return response.BadRequest(c, "query parameter id is required")
	}

	chain, err := h.service.Ancestors(c.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "invalid") {
			return response.NotFound(c, err.Error())
		}
		return response.Internal(c, err.Error())
	}
	return response.JSON(c, fiber.StatusOK, chain)
}

func parseIntDefault(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}
