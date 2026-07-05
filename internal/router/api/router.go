package api_router

import (
	"github.com/labstack/echo/v5"
	"go.uber.org/fx"
)

type APIRouter struct {
	fx.Out

	API *echo.Group `name:"api"`
}

type APIRouterParams struct {
	fx.In

	API *echo.Group `name:"api"`
}

func NewAPIRouter(app *echo.Echo) APIRouter {
	return APIRouter{
		API: app.Group("/api/v1"),
	}
}
