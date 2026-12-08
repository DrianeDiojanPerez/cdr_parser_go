package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"cdr_parser_go/internal/adapter/logger"
	"cdr_parser_go/internal/command"
	"cdr_parser_go/internal/config"
	"cdr_parser_go/internal/module/cdr/adapter/file"
	"cdr_parser_go/internal/module/ingest"
	"cdr_parser_go/internal/provider"
)

func main() {
	os.Exit(run())
}

func run() int {
	cmd, err := command.FromArgs(os.Args[1:])
	if errors.Is(err, command.ErrHelp) {
		fmt.Print(command.Usage())

		return 0
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	cfg, err := config.NewAppConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	log, logFile, err := logger.NewLogger(cfg.Logger)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	defer logFile.Close()

	slog.SetDefault(log)

	if cmd.Convert != nil {
		err = file.Convert(*cmd.Convert, cfg.Report)
	} else {
		err = watch(cfg)
	}

	if err != nil {
		slog.Error(err.Error())

		return 1
	}

	return 0
}

func watch(cfg *config.AppConfig) error {
	prv, err := provider.InjectDefaultProvider(cfg)
	if err != nil {
		return err
	}

	defer prv.Close()

	ingestModule, err := ingest.InjectDefaultProvider(prv)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return ingestModule.Watch(ctx)
}
