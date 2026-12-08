package metrics

import (
	"strings"

	"github.com/gin-gonic/gin"

	ginprometheus "github.com/zsais/go-gin-prometheus"
)

// NewGinPrometheus returns a new ginprometheus.Prometheus with the custom URL label mappings set up
func NewGinPrometheus(subsystem string) *ginprometheus.Prometheus {
	ginPrometheus := ginprometheus.NewPrometheus(subsystem)

	ginPrometheus.ReqCntURLLabelMappingFn = func(c *gin.Context) string {
		return getRequestURLLabel(c)
	}

	return ginPrometheus
}

func getRequestURLLabel(c *gin.Context) string {
	url := c.Request.URL.Path

	for _, p := range c.Params {
		url = strings.Replace(url, p.Value, ":"+p.Key, 1)
	}

	return url
}
