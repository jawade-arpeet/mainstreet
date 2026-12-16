package router

import (
	"mainstreet/internal/handler"
	"mainstreet/internal/middleware"
	v1 "mainstreet/internal/router/v1"

	"github.com/labstack/echo/v5"
)

func New(
	mw *middleware.Middleware,
	hdlr *handler.Handler,
) *echo.Echo {
	rtr := echo.New()

	rtr.Use(mw.Request.SetRequestID)
	apiGrp := rtr.Group("/api")

	v1.MountV1Routes(apiGrp, mw, hdlr)

	return rtr
}
