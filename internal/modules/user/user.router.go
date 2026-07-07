package user

import api_router "echo-template/internal/router/api"

func RegisterRoutes(
	router api_router.APIRouterParams,
	controller *Controller,
) {
	group := router.API.Group("/user")

	group.GET("/getUserInfo", controller.GetUserInfo)
	group.GET("/getUserList", controller.GetUserList)
	group.POST("/createUser", controller.CreateUser)
	group.POST("/updateUserInfo", controller.UpdateUserInfo)
	group.POST("/updateUserStatus", controller.UpdateUserStatus)
	group.POST("/resetUserPassword", controller.ResetUserPassword)
	group.POST("/deleteUser", controller.DeleteUser)
}
