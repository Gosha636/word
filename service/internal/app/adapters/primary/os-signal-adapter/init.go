package osSignalAdapter

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

type OsSignalAdapter struct {
	chError chan error
}

func New() *OsSignalAdapter {
	return &OsSignalAdapter{
		chError: make(chan error, 1),
	}
}

func (a *OsSignalAdapter) Start(ctx context.Context) error {
	osSignCh := make(chan os.Signal, 1)

	signal.Notify(osSignCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	select {
	case <-ctx.Done():
		err := ctx.Err()

		return err
	case sig := <-osSignCh:
		msg := fmt.Sprintf("\nПолучен сигнал [%s]\n", sig.String())
		err := errors.New(msg)

		return err
	}
}

func (a *OsSignalAdapter) Notify() <-chan error {
	return a.chError
}
