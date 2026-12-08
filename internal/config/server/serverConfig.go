package server

import (
	"time"

	"github.com/greencoda/confiq"

	"github.com/greencoda/pkg/util/config"
)

type Config struct {
	Port             string        `cfg:"port,default=:8000"`
	AllowCredentials bool          `cfg:"allowCredentials,default=true"`
	AllowedHeaders   []string      `cfg:"allowedHeaders,default=Content-Type,Origin,Authorization,X-API-Key"`
	AllowedMethods   []string      `cfg:"allowedMethods,default=GET,POST,PATCH,OPTIONS,DELETE"`
	AllowedOrigins   []string      `cfg:"allowedOrigins,default=http://localhost"`
	ExposedHeaders   []string      `cfg:"exposedHeaders,default=Content-Length"`
	MaxAge           time.Duration `cfg:"maxAge,default=12h"`
}

func NewConfig(configSet *confiq.ConfigSet) (*Config, error) {
	return config.LoadConfigFromSetWithPrefix[Config](configSet, "server")
}
