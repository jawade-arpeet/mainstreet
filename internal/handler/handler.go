package handler

import (
	"mainstreet/internal/service"
)

type Handler struct {
	Health *HealthHdlr
}

func New(svc *service.Service) *Handler {
	return &Handler{
		Health: newHealthHdlr(),
	}
}
