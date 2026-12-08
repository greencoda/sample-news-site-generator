package submodule

import (
	"go.uber.org/fx"

	logging_instrumentation "github.com/greencoda/sample-news-site-generator/internal/instrumentation/logging"
	metrics_instrumentation "github.com/greencoda/sample-news-site-generator/internal/instrumentation/metrics"
)

var InstrumentationModule = fx.Module(
	"instrumentation",
	fx.Provide(
		logging_instrumentation.NewZeroLogger,
	),
	fx.Supply(
		metrics_instrumentation.NewGinPrometheus("api"),
	),
)
