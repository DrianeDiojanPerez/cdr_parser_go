package watcher

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"cdr_parser_go/internal/module/ingest/core/domain"
	"cdr_parser_go/internal/shared/errdef"
)

type slowService struct {
	mu          sync.Mutex
	handled     map[string]int
	atOnce      int
	mostAtOnce  int
	failsFirst  map[string]bool
	takes       time.Duration
	removesFile bool
}

func (s *slowService) Handle(_ context.Context, path string) (domain.FileOutcome, error) {
	name := filepath.Base(path)

	s.mu.Lock()
	s.handled[name]++
	s.atOnce++
	s.mostAtOnce = max(s.mostAtOnce, s.atOnce)
	mustFail := s.failsFirst[name] && s.handled[name] == 1
	s.mu.Unlock()

	time.Sleep(s.takes)

	s.mu.Lock()
	s.atOnce--
	s.mu.Unlock()

	if mustFail {
		return domain.FileOutcome{}, errdef.NewUnavailable("ClickHouse is down")
	}

	if s.removesFile {
		os.Remove(path)
	}

	return domain.FileOutcome{}, nil
}

func (s *slowService) count(name string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.handled[name]
}

func (s *slowService) total() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	total := 0

	for _, times := range s.handled {
		total += times
	}

	return total
}

func runUntil(t *testing.T, folder string, workers int, service *slowService, isDone func() bool) {
	t.Helper()

	incoming := watchWithEvents(t, folder)
	ctx, stop := context.WithCancel(context.Background())
	stopped := make(chan error, 1)

	go func() { stopped <- hand(ctx, incoming, workers, service) }()

	deadline := time.Now().Add(longWait)

	for !isDone() && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}

	stop()

	select {
	case err := <-stopped:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(longWait):
		t.Fatal("the watcher did not stop")
	}

	if !isDone() {
		t.Fatal("the files were not handled in time")
	}
}

func TestFilesAreLoadedSeveralAtATimeAndNeverMoreThanAllowed(t *testing.T) {
	folder := t.TempDir()
	names := []string{"a.dat", "b.dat", "c.dat", "d.dat", "e.dat", "f.dat"}

	for _, name := range names {
		write(t, filepath.Join(folder, name), 10)
	}

	service := &slowService{handled: map[string]int{}, takes: 150 * time.Millisecond, removesFile: true}

	runUntil(t, folder, 3, service, func() bool { return service.total() == len(names) })

	for _, name := range names {
		if service.count(name) != 1 {
			t.Errorf("%s was handled %d times", name, service.count(name))
		}
	}

	if service.mostAtOnce != 3 {
		t.Errorf("most files at once = %d, want 3", service.mostAtOnce)
	}
}

func TestAFileThatCouldNotBeLoadedIsHandedInAgainLater(t *testing.T) {
	folder := t.TempDir()

	write(t, filepath.Join(folder, "a.dat"), 10)

	service := &slowService{
		handled:     map[string]int{},
		failsFirst:  map[string]bool{"a.dat": true},
		removesFile: true,
	}

	runUntil(t, folder, 2, service, func() bool { return service.count("a.dat") == 2 })
}

func TestAFileBeingLoadedIsFinishedBeforeTheWatcherStops(t *testing.T) {
	folder := t.TempDir()

	write(t, filepath.Join(folder, "a.dat"), 10)

	service := &slowService{handled: map[string]int{}, takes: 400 * time.Millisecond, removesFile: true}

	// Done as soon as the load starts, so the stop comes in the middle of it.
	runUntil(t, folder, 1, service, func() bool { return service.count("a.dat") == 1 })

	if _, err := os.Stat(filepath.Join(folder, "a.dat")); err == nil {
		t.Error("the watcher stopped before the load was finished")
	}
}
