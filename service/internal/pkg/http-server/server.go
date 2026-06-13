package http_server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
)

type Server struct {
	logger *slog.Logger
	server *http.Server
	config Config
}

type Config struct {
	Port              string        `yaml:"port"`
	StartMsg          string        `yaml:"start_msg"`
	ReadHeaderTimeout time.Duration `yaml:"read_header_timeout"`
	WriteTimeout      time.Duration `yaml:"write_timeout"`
	ReadTimeout       time.Duration `yaml:"read_timeout"`
	ShutdownTimeout   time.Duration `yaml:"shutdown_timeout"`
}

func New(logger *slog.Logger, config Config, handler http.Handler) *Server {
	server := &http.Server{
		Handler:           handler,
		ReadTimeout:       config.ReadTimeout,
		WriteTimeout:      config.WriteTimeout,
		ReadHeaderTimeout: config.ReadHeaderTimeout,
		Addr:              config.Port,
	}

	s := Server{
		logger: logger,
		server: server,
		config: config,
	}

	return &s
}

func (a *Server) Start(ctx context.Context) error {
	a.logger.Info(a.config.StartMsg)

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		<-ctx.Done()

		ctx, cancel := context.WithTimeout(context.Background(), a.config.ShutdownTimeout)
		defer cancel()

		err := a.server.Shutdown(ctx) //nolint:contextcheck // тут нужен именно новый контекст
		if err != nil {
			return err
		}

		return nil
	})

	g.Go(func() error {
		err := a.server.ListenAndServe()
		if err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				// ok
			} else {
				return err
			}
		}

		return nil
	})

	err := g.Wait()
	if err != nil {
		return err
	}

	return nil
}
