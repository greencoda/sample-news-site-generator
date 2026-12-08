package api

import (
	"context"

	"go.uber.org/fx"

	api_server "github.com/greencoda/sample-news-site-generator/internal/server/api"
)

type BootstrapParams struct {
	fx.In

	Lifecycle fx.Lifecycle

	APIServer api_server.IServer
}

func bootstrap(
	params BootstrapParams,
) {
	params.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			params.APIServer.Start(ctx)

			return nil
		},
		OnStop: func(ctx context.Context) error {
			params.APIServer.Stop(ctx)

			return nil
		},
	})
}
