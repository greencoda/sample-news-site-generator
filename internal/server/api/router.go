package api

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"go.uber.org/fx"

	zerolog_util "github.com/greencoda/pkg/util/zerolog"
	ginprometheus "github.com/zsais/go-gin-prometheus"

	"github.com/greencoda/pkg/constant/releaseStage"

	app_config "github.com/greencoda/sample-news-site-generator/internal/config/app"
	server_config "github.com/greencoda/sample-news-site-generator/internal/config/server"
	metrics_controller "github.com/greencoda/sample-news-site-generator/internal/controller/metrics"
	site_controller "github.com/greencoda/sample-news-site-generator/internal/controller/site"
	status_controller "github.com/greencoda/sample-news-site-generator/internal/controller/status"
)

type RouterParams struct {
	fx.In

	AppConfig    *app_config.Config
	ServerConfig *server_config.Config

	MetricsController *metrics_controller.Controller
	StatusController  *status_controller.Controller
	SiteController    *site_controller.Controller

	GinPrometheus *ginprometheus.Prometheus

	Logger zerolog.Logger
}

func NewRouter(
	params RouterParams,
) *gin.Engine {
	gin.DefaultWriter = zerolog_util.NewFixedLevelLogger(zerolog.DebugLevel, params.Logger)
	gin.DefaultErrorWriter = zerolog_util.NewFixedLevelLogger(zerolog.ErrorLevel, params.Logger)

	if params.AppConfig.ReleaseStage == releaseStage.PRODUCTION {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	// Sites are addressed by their first path segment; never redirect e.g.
	// "/florist-news/" <-> "/florist-news", the site controller handles both.
	router.RedirectTrailingSlash = false
	router.RedirectFixedPath = false

	router.Use(gin.Recovery())

	if params.AppConfig.LogSettings.LogServiceCalls {
		router.Use(gin.Logger())
	}

	router.Use(cors.New(cors.Config{
		AllowCredentials: params.ServerConfig.AllowCredentials,
		AllowHeaders:     params.ServerConfig.AllowedHeaders,
		AllowMethods:     params.ServerConfig.AllowedMethods,
		AllowOrigins:     params.ServerConfig.AllowedOrigins,
		ExposeHeaders:    params.ServerConfig.ExposedHeaders,
		MaxAge:           params.ServerConfig.MaxAge,
	}))

	// Register Prometheus middleware
	params.GinPrometheus.Use(router)

	// Instrumentation
	router.GET("/_status", params.StatusController.Handler)
	router.GET("/_metrics", params.MetricsController.Handler)

	// Sites: /<site>, /<site>/<anything>
	methods := []string{http.MethodGet, http.MethodHead}

	router.Match(methods, "/", params.SiteController.Index)
	router.Match(methods, "/_new", params.SiteController.Generate)
	router.Match(methods, "/:site", params.SiteController.Handler)
	router.Match(methods, "/:site/*path", params.SiteController.Handler)

	return router
}
