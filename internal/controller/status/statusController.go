package status

import (
	"net/http"

	"github.com/gin-gonic/gin"

	dto_status_controller "github.com/greencoda/sample-news-site-generator/internal/controller/status/dto"
)

type Controller struct{}

func NewController() *Controller {
	return &Controller{}
}

func (c *Controller) Handler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, dto_status_controller.ServiceStatus{
		Status: "OK",
	})
}
