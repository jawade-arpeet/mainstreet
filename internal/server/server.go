package server

import (
	"fmt"
	"mainstreet/internal/config"
	"mainstreet/internal/handler"
	"mainstreet/internal/middleware"
	"mainstreet/internal/repository"
	"mainstreet/internal/router"
	"mainstreet/internal/service"

	"github.com/labstack/echo/v5"
)

type Server struct {
	config *config.ServerCfg
	router *echo.Echo
}

func New() *Server {
	cfg := config.GetServerCfg()

	repo := repository.New()
	svc := service.New(repo)
	mw := middleware.New()
	hdlr := handler.New(svc)
	rtr := router.New(mw, hdlr)

	return &Server{config: cfg, router: rtr}
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.config.Port)
	return s.router.Start(addr)
}
