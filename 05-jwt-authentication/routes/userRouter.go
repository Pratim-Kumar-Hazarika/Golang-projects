package routes

import (
	"jwt-authentication/controllers"
	"jwt-authentication/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(incomingRequests *gin.Engine) {
	incomingRequests.Use(middleware.Authenticate())
	incomingRequests.GET("/users", controllers.GetUsers())
	incomingRequests.GET("/users/:user_id", controllers.GetUser())
}
