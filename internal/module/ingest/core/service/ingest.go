package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"sync/atomic"
	"time"

	cdr "cdr_parser_go/internal/module/cdr/core/service"
	"cdr_parser_go/internal/module/ingest/core/domain"
	"cdr_parser_go/internal/module/ingest/core/ports"
	"cdr_parser_go/internal/shared/errdef"
)

type IngestService struct {
	repository      ports.CdrRepository
	files           ports.FileStore
	notifier        ports.Notifier
	retryEvery      time.Duration
	toldAboutOutage atomic.Bool
	tableIsThere    atomic.Bool
}

// NewIngestService takes a nil notifier when no mail is set up.
func NewIngestService(repository ports.CdrRepository, files ports.FileStore, notifier ports.Notifier, retryEvery time.Duration) *IngestService {
	return &IngestService{
		repository: repository,
		files:      files,
		notifier:   notifier,
		retryEvery: retryEvery,
	}
}

type outcome struct {
	problems int
	report   string
	failed   *domain.Rejection
	tryAgain error
}

type loadResult int

const (
	loadedNow loadResult = iota
	loadedBefore
)

// Each of these clears by itself or by someone fixing a setting, so the
// file waits. None of them says anything about the file.
func whatIsUnavailable(problem error) string {
	var (
		unreachable *domain.DatabaseUnreachableError
		refused     *domain.DatabaseRefusedError
		storage     *domain.StorageError
	)

	switch {
	case errors.As(problem, &unreachable):
		return "ClickHouse cannot be reached"
	case errors.As(problem, &refused):
		return "ClickHouse refused the request"
	case errors.As(problem, &storage):
		return "the incoming folder cannot be written"
	default:
		return "the load could not be done"
	}
}

// A marker is left next to the file while its rows go in. If the program
// stops after the insert and before the file is moved, the next start
// finds the rows and the marker, and knows the load was its own.
func (s *IngestService) load(ctx context.Context, name string, records int, rowBinary []byte) (loadResult, *domain.Rejection, error) {
	table := s.repository.Table()
	expected := uint64(records)

	if !s.tableIsThere.Load() {
		if err := s.repository.CreateTableIfMissing(ctx); err != nil {
			return 0, nil, err
		}

		s.tableIsThere.Store(true)
	}

	already, err := s.repository.RowsOfFile(ctx, name)
	if err != nil {
		return 0, nil, err
	}

	if already > 0 {
		switch {
		case s.files.HasMarker(name) && already == expected:
			return loadedBefore, nil, nil
		case s.files.HasMarker(name):
			return 0, &domain.Rejection{Kind: domain.PartlyLoaded, Rows: already, Expected: expected, Table: table}, nil
		default:
			return 0, &domain.Rejection{Kind: domain.AlreadyLoaded, Rows: already, Table: table}, nil
		}
	}

	if expected == 0 {
		return loadedNow, nil, nil
	}

	if err := s.files.SetMarker(name); err != nil {
		return 0, nil, err
	}

	if err := s.repository.Insert(ctx, rowBinary); err != nil {
		return 0, nil, err
	}

	loaded, err := s.repository.RowsOfFile(ctx, name)
	if err != nil {
		return 0, nil, err
	}

	if loaded != expected {
		return 0, &domain.Rejection{Kind: domain.WrongRowCount, Loaded: loaded, Sent: expected, Table: table}, nil
	}

	return loadedNow, nil, nil
}

func (s *IngestService) handleFile(ctx context.Context, path, name string) (outcome, error) {
	slog.Info("file is complete, parsing", "file", name)

	input, err := s.files.Read(path)

	if err != nil || len(input) == 0 {
		reason := domain.Rejection{Kind: domain.Empty}

		if err != nil {
			reason = domain.Rejection{Kind: domain.Unreadable, Problem: err.Error()}

			var storage *domain.StorageError

			if errors.As(err, &storage) {
				reason.Problem = storage.Err.Error()
			}
		}

		if err := s.files.PutInFailed(path, name, nil, reason.String()); err != nil {
			return outcome{}, err
		}

		return outcome{failed: &reason}, nil
	}

	parsed := cdr.ParseCdrFile(input, []byte(name), s.repository.Table())
	report := parsed.Report.Render(name, parsed.Records)
	outputs := domain.Outputs{SQL: parsed.SQL, Report: report}

	if parsed.Report.FileIsCutShort() {
		reason := domain.Rejection{Kind: domain.CutShort, Records: parsed.Records}

		if err := s.files.PutInFailed(path, name, &outputs, reason.String()); err != nil {
			return outcome{}, err
		}

		return outcome{failed: &reason, report: report}, nil
	}

	result, refused, err := s.load(ctx, name, parsed.Records, parsed.RowBinary)
	if err != nil {
		return outcome{tryAgain: err}, nil
	}

	var done outcome

	if refused != nil {
		if err := s.files.PutInFailed(path, name, &outputs, refused.String()); err != nil {
			return outcome{}, err
		}

		done = outcome{failed: refused, report: report}
	} else {
		if err := s.files.PutInDone(path, name, outputs); err != nil {
			return outcome{}, err
		}

		slog.Info("file loaded and moved to the done folder",
			"file", name,
			"records", parsed.Records,
			"problems", parsed.Report.ProblemCount(),
			"table", s.repository.Table(),
			"found_loaded_from_before", result == loadedBefore,
		)

		done = outcome{problems: parsed.Report.ProblemCount(), report: report}
	}

	// The marker is only cleared once the file is out of the incoming
	// folder. If the move above fails, it stays for the next start.
	s.files.ClearMarker(name)

	return done, nil
}

// A mail that cannot be sent must never hold up the files.
func (s *IngestService) sendMail(subject, body string) {
	if s.notifier == nil {
		return
	}

	if err := s.notifier.Notify(subject, body); err != nil {
		slog.Error(err.Error(), "subject", subject)

		return
	}

	slog.Info("mail sent", "subject", subject)
}

func (s *IngestService) Handle(ctx context.Context, path string) (domain.FileOutcome, error) {
	name := filepath.Base(path)

	result, err := s.handleFile(ctx, path, name)

	switch {
	case err != nil:
		slog.Error(err.Error(), "file", name)
		s.sendMail(
			"CDR file could not be handled: "+name,
			fmt.Sprintf("%s could not be handled and may still be in the incoming folder.\n\nReason: %s\n", name, err),
		)

		return domain.FileOutcome{}, errdef.NewUnknown("the file could not be handled").WithCause(err)

	case result.tryAgain != nil:
		what := whatIsUnavailable(result.tryAgain)

		slog.Error(fmt.Sprintf("%s: %s, the file stays and is tried again", what, result.tryAgain), "file", name)

		// Every waiting file is tried again every few seconds, and one mail
		// for the whole outage is enough.
		if !s.toldAboutOutage.Swap(true) {
			s.sendMail(
				"CDR files are waiting, "+what,
				fmt.Sprintf(
					"%s could not be loaded and stays in %s. Other new files wait there too.\n\n"+
						"Reason: %s\n\n"+
						"Each file is tried again every %d seconds. No more mail is sent "+
						"about this until a file is loaded again.\n",
					name, s.files.IncomingFolder(), result.tryAgain, int(s.retryEvery.Seconds()),
				),
			)
		}

		return domain.FileOutcome{}, errdef.NewUnavailable(what).WithCause(result.tryAgain)

	case result.failed != nil:
		slog.Warn(result.failed.String()+", moved to the failed folder", "file", name)
		s.sendMail(
			"CDR file failed: "+name,
			fmt.Sprintf("%s was not loaded and was moved to %s.\n\nReason: %s\n\n%s",
				name, s.files.FailedFolder(), result.failed, result.report),
		)

		return domain.FileOutcome{Rejection: result.failed}, nil

	default:
		s.toldAboutOutage.Store(false)

		if result.problems > 0 {
			s.sendMail(
				fmt.Sprintf("CDR file loaded with problems (%d): %s", result.problems, name),
				fmt.Sprintf("%s was loaded into %s and moved to %s.\nIts rows are in. Things skipped in it: %d.\n\n%s",
					name, s.repository.Table(), s.files.DoneFolder(), result.problems, result.report),
			)
		}

		return domain.FileOutcome{Problems: result.problems}, nil
	}
}
