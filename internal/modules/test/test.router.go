package test

import api_router "echo-template/internal/router/api"

func RegisterRoutes(
	router api_router.APIRouterParams,
	controller *Controller,
) {
	router.API.GET("/test", controller.Hello)
}
