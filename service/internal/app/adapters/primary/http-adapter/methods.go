package http_adapter

import "context"

func (a HttpAdapter) Start(ctx context.Context) error {
	return a.server.Start(ctx)
}
