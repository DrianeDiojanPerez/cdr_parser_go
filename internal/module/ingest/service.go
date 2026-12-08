package ingest

import (
	"cdr_parser_go/internal/module/ingest/adapter/notifier"
	"cdr_parser_go/internal/module/ingest/adapter/repository"
	"cdr_parser_go/internal/module/ingest/adapter/storage"
	"cdr_parser_go/internal/module/ingest/core/ports"
	"cdr_parser_go/internal/module/ingest/core/service"
	"cdr_parser_go/internal/provider"
)

type Service struct {
	Ingest ports.IngestService
}

func NewService(prv *provider.Provider) (*Service, error) {
	cdrRepository, err := repository.NewClickhouseCdrRepository(prv.D, prv.C.Clickhouse.Table)
	if err != nil {
		return nil, err
	}

	files, err := storage.NewDiskFileStore(prv.C.Folders)
	if err != nil {
		return nil, err
	}

	// A nil mailer inside a notifier would not be a nil notifier.
	var mailNotifier ports.Notifier

	if prv.Mail != nil {
		mailNotifier = notifier.NewMailNotifier(prv.Mail)
	}

	return &Service{
		Ingest: service.NewIngestService(cdrRepository, files, mailNotifier, prv.C.Folders.Quiet),
	}, nil
}
