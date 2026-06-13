package api_controller

import (
	api_service "word/internal/app/application/api-service"
	"word/internal/pkg/interfaces"
)

type Controller struct {
	logger  interfaces.Logger
	service *api_service.ApiService
}

func New(logger interfaces.Logger, service *api_service.ApiService) *Controller {
	return &Controller{
		logger:  logger,
		service: service,
	}
}
