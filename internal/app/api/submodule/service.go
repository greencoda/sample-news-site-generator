package submodule

import (
	"go.uber.org/fx"

	site_service "github.com/greencoda/sample-news-site-generator/internal/service/site"
)

var ServiceModule = fx.Module(
	"service",
	fx.Provide(
		site_service.NewService,
	),
)
