package main

import (
	"log"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"subscription_service/database"
	"subscription_service/routes"

	_ "subscription_service/docs"
)

func main() {
	database.Init()

	r := routes.SetupRouter()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	err := r.Run(":8080")
	if err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}

