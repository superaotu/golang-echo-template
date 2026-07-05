package test

import api_router "echo-template/internal/router/api"

func RegisterRoutes(
	router api_router.APIRouterParams,
	controller *Controller,
) {
	router.API.GET("/test", controller.Hello)
	router.API.GET("/test/:id", controller.GetItem)
	router.API.GET("/test/list", controller.ListItems)
}
