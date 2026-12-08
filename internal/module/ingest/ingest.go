package ingest

import (
	"context"

	"cdr_parser_go/internal/module/ingest/adapter/watcher"
	"cdr_parser_go/internal/provider"
)

type Provider struct {
	P *provider.Provider
	S *Service
}

func InjectDefaultProvider(prv *provider.Provider) (*Provider, error) {
	svc, err := NewService(prv)
	if err != nil {
		return nil, err
	}

	return &Provider{P: prv, S: svc}, nil
}

func (prv *Provider) Watch(ctx context.Context) error {
	return watcher.Run(ctx, prv.P.C.Folders, prv.S.Ingest)
}
