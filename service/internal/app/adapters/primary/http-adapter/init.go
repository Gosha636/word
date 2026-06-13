package http_adapter

import (
	api_controller "word/internal/app/adapters/primary/http-adapter/api-controller"
	"word/internal/app/adapters/primary/http-adapter/router"
	api_service "word/internal/app/application/api-service"
	"word/internal/app/domain/config"
	http_server "word/internal/pkg/http-server"
	"word/internal/pkg/interfaces"
)

type HttpAdapter struct {
	server *http_server.Server
}

func New(logger interfaces.Logger, config config.HttpAdapter, apiSvc *api_service.ApiService) *HttpAdapter {
	r := router.New(config.Router)

	ctr := api_controller.New(logger, apiSvc)
	r.AppendRoutes(ctr)

	router := r.Router()

	s := http_server.New(logger.GetSlog(), config.Server, router)

	return &HttpAdapter{
		server: s,
	}
}
