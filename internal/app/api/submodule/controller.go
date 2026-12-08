package submodule

import (
	"go.uber.org/fx"

	metrics_controller "github.com/greencoda/sample-news-site-generator/internal/controller/metrics"
	site_controller "github.com/greencoda/sample-news-site-generator/internal/controller/site"
	status_controller "github.com/greencoda/sample-news-site-generator/internal/controller/status"
)

var ControllerModule = fx.Module(
	"controller",
	fx.Provide(
		metrics_controller.NewController,
		status_controller.NewController,
		site_controller.NewController,
	),
)
