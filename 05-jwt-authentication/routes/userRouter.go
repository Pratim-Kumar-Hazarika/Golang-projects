package routes

import (
	"jwt-authentication/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(incomingRequests *gin.Engine) {
	incomingRequests.Use(middleware.Authenticate())
	incomingRequests.GET("/users", controller.GetUsers())
	incomingRequests.GET("/users/:user_id", controller.GetUser())
}
