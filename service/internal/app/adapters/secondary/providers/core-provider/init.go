package core_provider

import (
	"github.com/go-resty/resty/v2"
	"word/internal/app/domain/config"
	"word/internal/pkg/helpers"
	"word/internal/pkg/interfaces"
	providerhelpers "word/internal/pkg/provider-helpers"
)

type CoreProvider struct {
	logger interfaces.Logger
	config config.CoreProvider
	client *resty.Client
}

func New(
	l interfaces.Logger,
	config config.CoreProvider,
) *CoreProvider {
	err := providerhelpers.ValidateEndpoints(config.Endpoints)
	if err != nil {
		l.WriteFatal(err.Error(), helpers.GetFunctionName())
	}

	client := resty.New().
		SetBaseURL(config.Host).
		SetRetryCount(3).
		AddRetryCondition(providerhelpers.RetryCondition).
		SetDisableWarn(true)

	return &CoreProvider{
		logger: l,
		config: config,
		client: client,
	}
}
