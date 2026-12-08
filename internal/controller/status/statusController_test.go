package status_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	byteBuffer_test_util "github.com/greencoda/pkg/util/test/byteBuffer"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/greencoda/sample-news-site-generator/internal/controller/status"
)

func Test_NewController(t *testing.T) {
	Convey("With a valid controller", t, func() {
		statusController := status.NewController()

		Convey("With a valid context", func() {
			httpTestRecorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(httpTestRecorder)
			ctx.Request, _ = http.NewRequest(http.MethodPost, "/", nil)

			statusController.Handler(ctx)

			So(httpTestRecorder.Code, ShouldEqual, http.StatusOK)
			So(byteBuffer_test_util.BytesBufferToStringOrEmpty(httpTestRecorder.Body), ShouldEqual, `{"status":"OK"}`)
		})
	})
}
