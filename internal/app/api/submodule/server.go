package submodule

import (
	"go.uber.org/fx"

	api_server "github.com/greencoda/sample-news-site-generator/internal/server/api"
)

var ServerModule = fx.Module(
	"server",
	fx.Provide(
		api_server.NewRouter,
		api_server.NewServer,
	),
)
