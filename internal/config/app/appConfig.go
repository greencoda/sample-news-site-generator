package app

import (
	"github.com/greencoda/confiq"

	"github.com/greencoda/pkg/constant/releaseStage"
	"github.com/greencoda/pkg/instrumentation/logging/logFormat"
	"github.com/greencoda/pkg/instrumentation/logging/logLevel"
	"github.com/greencoda/pkg/util/config"
)

type LogSettings struct {
	Format          logFormat.LogFormat `cfg:"format,default=json"`
	Level           logLevel.LogLevel   `cfg:"level,default=info"`
	LogServiceCalls bool                `cfg:"logServiceCalls,default=true"`
}

type Config struct {
	LogSettings  LogSettings               `cfg:"logSettings"`
	ReleaseStage releaseStage.ReleaseStage `cfg:"releaseStage,default=local"`
	ImageID      string                    `cfg:"imageID,default=local"`
}

func NewConfig(configSet *confiq.ConfigSet) (*Config, error) {
	return config.LoadConfigFromSetWithPrefix[Config](configSet, "app")
}
