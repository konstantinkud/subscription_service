package routes

import (
	"subscription_service/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/subscriptions")
	{

		api.POST("/", handlers.CreateSubscription)

		api.GET("/", handlers.GetAllSubscriptions)

		api.GET("/:id", handlers.GetSubscriptionByID)

		api.PUT("/:id", handlers.UpdateSubscription)

		api.DELETE("/:id", handlers.DeleteSubscription)

		api.GET("/total", handlers.GetTotalCost)
	}

	return r
}
