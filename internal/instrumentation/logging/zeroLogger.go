package logging

import (
	"github.com/rs/zerolog"

	logging_instrumentation "github.com/greencoda/pkg/instrumentation/logging"

	app_config "github.com/greencoda/sample-news-site-generator/internal/config/app"
)

// NewZeroLogger returns a new zerolog.Logger set up based on the release stage
func NewZeroLogger(appConfig *app_config.Config) zerolog.Logger {
	return logging_instrumentation.NewZeroLogger(
		logging_instrumentation.ZeroLoggerParams{
			LogLevel:  appConfig.LogSettings.Level,
			LogFormat: appConfig.LogSettings.Format,
		},
	)
}
