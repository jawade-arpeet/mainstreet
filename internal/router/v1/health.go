package v1

import (
	"mainstreet/internal/handler"

	"github.com/labstack/echo/v5"
)

func mountHealthRoutes(
	routerGrp *echo.Group,
	healthHdlr *handler.HealthHdlr,
) {
	healthGrp := routerGrp.Group("/health")

	healthGrp.GET("/check", healthHdlr.Check)
}
