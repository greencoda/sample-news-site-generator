package metrics

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Controller struct {
	handler http.Handler
}

func NewController() *Controller {
	return &Controller{
		handler: promhttp.Handler(),
	}
}

func (c *Controller) Handler(ctx *gin.Context) {
	c.handler.ServeHTTP(ctx.Writer, ctx.Request)
}
