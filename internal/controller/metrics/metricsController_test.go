package metrics_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/greencoda/sample-news-site-generator/internal/controller/metrics"
)

func Test_NewController(t *testing.T) {
	Convey("With a valid controller", t, func() {
		metricsController := metrics.NewController()

		Convey("With a valid context", func() {
			httpTestRecorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(httpTestRecorder)
			ctx.Request, _ = http.NewRequest(http.MethodPost, "/", nil)
			metricsController.Handler(ctx)

			So(metricsController.Handler, ShouldNotBeNil)
		})
	})
}
