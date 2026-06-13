package main

import (
	"context"
	"os"
	http_adapter "word/internal/app/adapters/primary/http-adapter"
	osSignalAdapter "word/internal/app/adapters/primary/os-signal-adapter"
	core_provider "word/internal/app/adapters/secondary/providers/core-provider"
	word_repository "word/internal/app/adapters/secondary/repositories/word-repository"
	api_service "word/internal/app/application/api-service"
	context_service "word/internal/app/application/context-service"
	progress_service "word/internal/app/application/progress-service"
	text_service "word/internal/app/application/text-service"
	token_service "word/internal/app/application/token-service"
	cfg "word/internal/app/domain/config"
	db_connection "word/internal/app/infrastructure/db-connection"
	"word/internal/pkg/config"
	"word/internal/pkg/graceful"

	"word/internal/pkg/environment"
	"word/internal/pkg/interfaces"
	"word/internal/pkg/logger"
)

func main() {
	cfg := config.New()

	l := logger.New()

	environment.PrepareEnvVariables(l)

	app := newApp(l, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gr := graceful.New(
		graceful.NewProcess(osSignalAdapter.New()),
		graceful.NewProcess(app.httpAdapter),
	)

	err := gr.Start(ctx)
	if err != nil {

		os.Exit(1) //nolint:gocritic
	}
}

type App struct {
	httpAdapter *http_adapter.HttpAdapter
}

func newApp(l interfaces.Logger, cfg cfg.Config) App {

	wordDBConnection := db_connection.New(l, cfg.Infrastructure.WordDBConnection)
	repositories := cfg.Adapters.Secondary.Repositories

	wordRepo := word_repository.New(l, wordDBConnection, repositories.Word)

	coreProvider := core_provider.New(l, cfg.Adapters.Secondary.Providers.CoreProvider)

	tokenService := token_service.New(l)
	contextService := context_service.New(l)
	textService := text_service.New(l, coreProvider, wordRepo, tokenService, contextService)
	progressService := progress_service.New(l, coreProvider)

	apiSvc := api_service.New(l,
		wordRepo,
		textService,
		progressService,
	)

	httpAdapter := http_adapter.New(l,
		cfg.Adapters.Primary.HttpAdapter,
		apiSvc)

	return App{
		httpAdapter: httpAdapter,
	}
}
