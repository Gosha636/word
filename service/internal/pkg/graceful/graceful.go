package graceful

import (
	"context"
	"log"

	"golang.org/x/sync/errgroup"
)

type starter interface {
	Start(ctx context.Context) error
}

type graceful struct {
	processes []process
}

type process struct {
	starter  starter
	disabled bool
}

func NewProcess(starter starter) process {
	return process{
		starter:  starter,
		disabled: false,
	}
}

func (p process) Disable(d bool) process {
	p.disabled = d

	return p
}

func New(processes ...process) *graceful {
	return &graceful{
		processes: processes,
	}
}

func (gr *graceful) Start(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	for _, process := range gr.processes {
		if process.disabled {
			continue
		}

		f := func() error {
			err := process.starter.Start(ctx)
			if err != nil {
				log.Println(err)
				log.Println("Start graceful shutdown")

				return err
			}

			return nil
		}

		g.Go(f)
	}

	err := g.Wait()
	if err != nil {
		return err
	}

	return nil
}
