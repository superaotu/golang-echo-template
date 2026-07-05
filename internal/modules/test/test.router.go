package test

import api_router "echo-template/internal/router/api"

func RegisterRoutes(
	router api_router.APIRouterParams,
	controller *Controller,
) {
	router.API.GET("/test", controller.Hello)
	router.API.GET("/test/list", controller.ListItems)

	// GORM 示例路由（放在 :id 之前，避免参数冲突）
	router.API.GET("/test/gorm", controller.ListGormItems)
	router.API.GET("/test/gorm/:id", controller.GetGormItem)
	router.API.POST("/test/gorm", controller.CreateGormItem)

	// 参数化路由放在最后
	router.API.GET("/test/:id", controller.GetItem)
}
