package main

import (
	"github.com/Fardan-Nurhidayat/mrt-schedule-api/modules/stasion"
	"github.com/gin-gonic/gin"
)

func main() {
	r := InitializeRouter()
	r.Run()
}

func InitializeRouter() *gin.Engine {
	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()
	api := r.Group("/api/v1")
	stasion.Initiate(api)

	return r
}
