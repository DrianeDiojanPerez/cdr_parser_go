package watcher

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"cdr_parser_go/internal/config"
	"cdr_parser_go/internal/module/ingest/core/ports"
	"cdr_parser_go/internal/shared/errdef"
)

type finishedFile struct {
	path     string
	tryAgain bool
}

var errWatcherStopped = errors.New("the folder watcher stopped")

func Run(ctx context.Context, folders config.Folders, service ports.IngestService) error {
	incoming, err := Watch(folders.Incoming, folders.Quiet)
	if err != nil {
		return err
	}

	defer incoming.Close()

	return hand(ctx, incoming, folders.ParallelFiles, service)
}

func hand(ctx context.Context, incoming *Incoming, workerCount int, service ports.IngestService) error {
	// A load that is cut off in the middle leaves its marker behind and
	// sends a mail, so the workers do not stop when ctx does.
	loading := context.WithoutCancel(ctx)

	work := make(chan string)
	// Room for every worker, so none waits to report after the loop ends.
	finished := make(chan finishedFile, workerCount)

	var workers sync.WaitGroup

	for range workerCount {
		workers.Go(func() {
			for path := range work {
				_, err := service.Handle(loading, path)

				finished <- finishedFile{path: path, tryAgain: errdef.IsUnavailable(err)}
			}
		})
	}

	defer func() {
		close(work)
		workers.Wait()
	}()

	tick := time.NewTicker(incoming.Tick())
	defer tick.Stop()

	// Only this goroutine touches the two, so they need no lock. A file
	// that is written again while it is being loaded shows up as complete a
	// second time. It must wait, or its rows would go in twice.
	inFlight := make(map[string]bool)
	lastLook := time.Now()

	for {
		for len(inFlight) < workerCount {
			path, isReady := incoming.TakeReady()
			if !isReady {
				break
			}

			if inFlight[path] {
				incoming.TryAgainLater(path)

				continue
			}

			inFlight[path] = true
			work <- path
		}

		select {
		case <-ctx.Done():
			slog.Info("stopping, files that are being loaded are finished first", "files", len(inFlight))

			return nil

		case done := <-finished:
			delete(inFlight, done.path)

			if done.tryAgain {
				incoming.TryAgainLater(done.path)
			} else {
				incoming.Finished(done.path)
			}

		case event, isOpen := <-incoming.Events():
			if !isOpen {
				return errWatcherStopped
			}

			incoming.Apply(event)

		case problem, isOpen := <-incoming.Errors():
			if !isOpen {
				return errWatcherStopped
			}

			if err := incoming.ApplyError(problem); err != nil {
				return err
			}

		case now := <-tick.C:
			if incoming.UsesEvents() || now.Sub(lastLook) < incoming.PollEvery() {
				continue
			}

			lastLook = now

			if err := incoming.LookAtFolder(); err != nil {
				return err
			}
		}
	}
}
