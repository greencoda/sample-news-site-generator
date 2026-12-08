package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"go.uber.org/fx"

	server_config "github.com/greencoda/sample-news-site-generator/internal/config/server"
)

const serverName = "API"

type IServer interface {
	Start(context.Context)
	Stop(context.Context)
}

type Server struct {
	httpServer *http.Server

	logger zerolog.Logger
}

type ServerParams struct {
	fx.In

	Router       *gin.Engine
	ServerConfig *server_config.Config

	Logger zerolog.Logger
}

func NewServer(
	params ServerParams,
) IServer {
	server := Server{
		logger: params.Logger,
		httpServer: &http.Server{
			Addr:    ":" + params.ServerConfig.Port,
			Handler: params.Router,
		},
	}

	return &server
}

func (s *Server) Start(ctx context.Context) {
	s.logger.Info().Msgf("starting %s on port %s", serverName, s.httpServer.Addr)
	go s.startHTTPServer()
}

func (s *Server) Stop(ctx context.Context) {
	s.logger.Info().Msgf("stopping %s", serverName)
	s.stopHTTPServer(ctx)
}

func (s *Server) startHTTPServer() {
	if err := s.httpServer.ListenAndServe(); err != nil {
		panic(err)
	}
}

func (s *Server) stopHTTPServer(ctx context.Context) {
	err := s.httpServer.Shutdown(ctx)
	if err != nil {
		panic(err)
	}
}
