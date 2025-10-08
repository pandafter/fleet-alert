package http

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/tu-org/fleet-alerts/services/api-ingestor/internal/validation"
)

type VehicleEvent struct {
	VehicleID string    `json:"vehicleId" validate:"required"`
	Timestamp time.Time `json:"timestamp" validate:"required"`
	Type      string    `json:"type" validate:"required,oneof=Telemetry Emergency"`
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	Status    any       `json:"status"`
}


type Publisher interface {
	Publish(ctx context.Context, payload any) error
}

type Handler struct {
	queue     Publisher
	validator *validation.Validator
}

func NewHandler(q Publisher) *Handler {
	return &Handler{queue: q, validator: validation.New()}
}

func (h *Handler) PostEvents(c *fiber.Ctx) error {
	var ev VehicleEvent
	if err := c.BodyParser(&ev); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid json")
	}
	if err := h.validator.Validate(ev); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	msg := map[string]any{
		"id":         uuid.NewString(),
		"receivedAt": time.Now().UTC().Format(time.RFC3339Nano),
		"payload":    ev,
	}

	if err := h.queue.Publish(c.Context(), msg); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "queue error")
	}
	return c.SendStatus(fiber.StatusAccepted)
}
