package v1

import (
	"mainstreet/internal/handler"
	"mainstreet/internal/middleware"

	"github.com/labstack/echo/v5"
)

func MountV1Routes(
	routerGrp *echo.Group,
	mw *middleware.Middleware,
	hdlr *handler.Handler,
) {
	v1Grp := routerGrp.Group("/v1")

	mountHealthRoutes(v1Grp, hdlr.Health)
}
