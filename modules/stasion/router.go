package stasion

import (
	"net/http"

	"github.com/Fardan-Nurhidayat/mrt-schedule-api/common/response"
	"github.com/gin-gonic/gin"
)

func Initiate(router *gin.RouterGroup) {
	stasionService := Newservice()
	stasion := router.Group("/stasion")
	stasion.GET("", func(c *gin.Context) {
		GetAllStasions(c, stasionService)
	})
}

func GetAllStasions(c *gin.Context, service Service) {
	datas, err := service.GetAllStasions()
	if err != nil {
		c.JSON(http.StatusBadRequest, response.APIResponse{
			Success: false,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}
	c.JSON(http.StatusOK, response.APIResponse{
		Success: true,
		Message: "Success",
		Data:    datas,
	})
}
