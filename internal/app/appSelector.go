package app

import (
	app_util "github.com/greencoda/pkg/util/app"

	api_app "github.com/greencoda/sample-news-site-generator/internal/app/api"
)

const appNameAPI = "api"

func NewAppSelector(configFilePath *string) *app_util.Selector {
	if configFilePath == nil {
		return nil
	}

	return app_util.NewSelector(
		app_util.SelectorParams{
			AppMap: map[string]func(){
				appNameAPI: func() {
					api_app.NewApp(configFilePath).Run()
				},
			},
			DefaultApp: appNameAPI,
		},
	)
}
