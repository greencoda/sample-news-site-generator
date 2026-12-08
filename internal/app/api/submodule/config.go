package submodule

import (
	"go.uber.org/fx"

	config_util "github.com/greencoda/pkg/util/config"

	app_config "github.com/greencoda/sample-news-site-generator/internal/config/app"
	server_config "github.com/greencoda/sample-news-site-generator/internal/config/server"
	site_config "github.com/greencoda/sample-news-site-generator/internal/config/site"
)

var ConfigModule = fx.Module(
	"config",
	fx.Provide(
		config_util.LoadConfigYAML,
	),
	fx.Provide(
		app_config.NewConfig,
		server_config.NewConfig,
		site_config.NewConfig,
	),
)
