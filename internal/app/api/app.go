package api

import (
	"go.uber.org/fx"

	config_util "github.com/greencoda/pkg/util/config"

	submodule_api_app "github.com/greencoda/sample-news-site-generator/internal/app/api/submodule"
	logging_instrumentation "github.com/greencoda/sample-news-site-generator/internal/instrumentation/logging"
)

func NewApp(configFilename *string) *fx.App {
	if configFilename == nil {
		return nil
	}

	return fx.New(
		fx.Supply(
			config_util.ConfigFilename(*configFilename),
		),
		fx.WithLogger(
			logging_instrumentation.NewFXLogger,
		),
		submodule_api_app.ConfigModule,
		submodule_api_app.ControllerModule,
		submodule_api_app.ErrorHandlerModule,
		submodule_api_app.InstrumentationModule,
		submodule_api_app.ServerModule,
		submodule_api_app.ServiceModule,
		fx.Invoke(bootstrap),
	)
}
