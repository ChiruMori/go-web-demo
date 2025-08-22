package main

import (
	db "demo/db"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	v1 := router.Group("/api/v1/trace")
	{
		v1.GET("/weather/:days", db.GetWeather)
		v1.GET("/soil/:days", db.GetSoil)
	}
	// 在8999端口启动服务
	router.Run(":8999")
}
