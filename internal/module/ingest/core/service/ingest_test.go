package service

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"cdr_parser_go/internal/module/ingest/core/domain"
	"cdr_parser_go/internal/shared/errdef"
)

const records = 3

var (
	voice        = fixture("voice.bin")
	unknownField = fixture("voice_stops.bin")
)

func fixture(name string) []byte {
	content, err := os.ReadFile("../../../../../tests/fixtures/" + name)
	if err != nil {
		panic(err)
	}

	return content
}

type world struct {
	t          *testing.T
	repository *inMemoryRepository
	files      *inMemoryFiles
	notifier   *inMemoryNotifier
	service    *IngestService
}

func newWorld(t *testing.T) *world {
	repository := &inMemoryRepository{}
	files := &inMemoryFiles{}
	notifier := &inMemoryNotifier{}

	return &world{
		t:          t,
		repository: repository,
		files:      files,
		notifier:   notifier,
		service:    NewIngestService(repository, files, notifier, 10*time.Second),
	}
}

func (w *world) handle(name string, content []byte) (domain.FileOutcome, error) {
	w.files.add(name, content)
	w.repository.expect(name, records)

	return w.service.Handle(context.Background(), "/incoming/"+name)
}

func (w *world) failedReason(name string) string {
	for _, failed := range w.files.failed {
		if failed.name == name {
			return failed.reason
		}
	}

	return ""
}

func (w *world) wantSubjects(want ...string) {
	w.t.Helper()

	if !slices.Equal(w.notifier.subjects, want) {
		w.t.Errorf("mail subjects = %q, want %q", w.notifier.subjects, want)
	}
}

func (w *world) wantDone(want ...string) {
	w.t.Helper()

	if !slices.Equal(w.files.done, want) {
		w.t.Errorf("done = %q, want %q", w.files.done, want)
	}
}

func (w *world) wantInserts(want int) {
	w.t.Helper()

	if w.repository.inserts != want {
		w.t.Errorf("inserts = %d, want %d", w.repository.inserts, want)
	}
}

func wantUnavailable(t *testing.T, err error) {
	t.Helper()

	if !errdef.IsUnavailable(err) {
		t.Errorf("got %v, want an unavailable error", err)
	}
}

func wantContains(t *testing.T, text, part string) {
	t.Helper()

	if !strings.Contains(text, part) {
		t.Errorf("%q does not hold %q", text, part)
	}
}

func TestACleanFileIsLoadedMovedToDoneAndSendsNoMail(t *testing.T) {
	w := newWorld(t)

	if _, err := w.handle("a.dat", voice); err != nil {
		t.Fatal(err)
	}

	if w.repository.rowsFor("a.dat") != records {
		t.Errorf("rows = %d", w.repository.rowsFor("a.dat"))
	}

	w.wantDone("a.dat")
	w.wantSubjects()

	if w.files.HasMarker("a.dat") {
		t.Error("the marker must be gone")
	}
}

func TestAFileWithASkippedFieldIsLoadedAndMailed(t *testing.T) {
	w := newWorld(t)

	w.handle("a.dat", unknownField)

	w.wantDone("a.dat")
	w.wantSubjects("CDR file loaded with problems (1): a.dat")
}

func TestACutFileIsNotLoadedAndGoesToFailed(t *testing.T) {
	w := newWorld(t)

	w.handle("a.dat", voice[:300])

	w.wantInserts(0)
	wantContains(t, w.failedReason("a.dat"), "cut short")
	w.wantSubjects("CDR file failed: a.dat")
}

func TestAnEmptyFileGoesToFailed(t *testing.T) {
	w := newWorld(t)

	w.handle("a.dat", nil)

	if w.failedReason("a.dat") != "the file is empty" {
		t.Errorf("reason = %q", w.failedReason("a.dat"))
	}

	w.wantInserts(0)
}

func TestAFileNameThatWasLoadedBeforeIsRefused(t *testing.T) {
	w := newWorld(t)

	w.handle("a.dat", voice)
	w.handle("a.dat", voice)

	w.wantInserts(1)
	wantContains(t, w.failedReason("a.dat"), "already loaded")
	w.wantSubjects("CDR file failed: a.dat")
}

func TestALoadThatStoppedAfterTheInsertIsFinishedWithoutASecondInsert(t *testing.T) {
	w := newWorld(t)

	w.repository.setRows("a.dat", records)
	w.files.markers = append(w.files.markers, "a.dat")
	w.handle("a.dat", voice)

	w.wantInserts(0)
	w.wantDone("a.dat")

	if w.files.HasMarker("a.dat") {
		t.Error("the marker must be gone")
	}
}

func TestALoadThatStoppedPartWayIsRefused(t *testing.T) {
	w := newWorld(t)

	w.repository.setRows("a.dat", 1)
	w.files.markers = append(w.files.markers, "a.dat")
	w.handle("a.dat", voice)

	w.wantInserts(0)
	wantContains(t, w.failedReason("a.dat"), "1 of 3 rows")
}

func TestAWrongRowCountAfterTheInsertSendsTheFileToFailed(t *testing.T) {
	w := newWorld(t)

	kept := uint64(2)
	w.repository.rowsKeptByInsert = &kept
	w.handle("a.dat", voice)

	wantContains(t, w.failedReason("a.dat"), "2 rows are in")
}

func TestTheMarkerStaysWhenTheFileCannotBeMovedAfterTheInsert(t *testing.T) {
	w := newWorld(t)

	w.files.cannotMove = true
	w.handle("a.dat", voice)

	if w.repository.rowsFor("a.dat") != records || !w.files.HasMarker("a.dat") {
		t.Error("the rows and the marker must both be there")
	}

	w.wantSubjects("CDR file could not be handled: a.dat")

	w.files.cannotMove = false
	w.handle("a.dat", voice)

	w.wantInserts(1)
	w.wantDone("a.dat")
}

func TestAnOutageSendsOneMailAndALaterLoadAllowsTheNextOne(t *testing.T) {
	w := newWorld(t)

	w.repository.isDown = true

	_, err := w.handle("a.dat", voice)
	wantUnavailable(t, err)

	_, err = w.handle("b.dat", voice)
	wantUnavailable(t, err)

	w.wantSubjects("CDR files are waiting, ClickHouse cannot be reached")
	w.wantDone()

	w.repository.isDown = false

	if _, err := w.handle("a.dat", voice); err != nil {
		t.Fatal(err)
	}

	w.repository.isDown = true
	w.handle("c.dat", voice)

	if len(w.notifier.subjects) != 2 {
		t.Errorf("mails = %d, want 2", len(w.notifier.subjects))
	}
}

func TestAMarkerThatCannotBeWrittenMeansNoInsertAndALaterTry(t *testing.T) {
	w := newWorld(t)

	w.files.cannotMark = true

	_, err := w.handle("a.dat", voice)
	wantUnavailable(t, err)
	w.wantInserts(0)
	w.wantDone()

	w.files.cannotMark = false

	if _, err := w.handle("a.dat", voice); err != nil {
		t.Fatal(err)
	}

	w.wantInserts(1)
}

func TestAFileThatCannotBeReadGoesToFailed(t *testing.T) {
	w := newWorld(t)

	w.repository.expect("gone.dat", records)

	outcome, err := w.service.Handle(context.Background(), "/incoming/gone.dat")
	if err != nil {
		t.Fatal(err)
	}

	want := domain.Rejection{Kind: domain.Unreadable, Problem: "permission denied"}

	if outcome.Rejection == nil || *outcome.Rejection != want {
		t.Errorf("got %+v", outcome.Rejection)
	}

	wantContains(t, w.failedReason("gone.dat"), "cannot be read")
	w.wantInserts(0)
}

func TestAnInsertWhoseAnswerIsLostIsFinishedOnTheNextTryWithoutASecondInsert(t *testing.T) {
	w := newWorld(t)

	w.repository.insertAnswerIsLost = true

	_, err := w.handle("a.dat", voice)
	wantUnavailable(t, err)

	if w.repository.rowsFor("a.dat") != records {
		t.Errorf("rows = %d", w.repository.rowsFor("a.dat"))
	}

	w.repository.insertAnswerIsLost = false

	if _, err := w.handle("a.dat", voice); err != nil {
		t.Fatal(err)
	}

	w.wantInserts(1)
	w.wantDone("a.dat")
}

func TestTheReasonsForAFailedFileReadAsTheyAlwaysDid(t *testing.T) {
	w := newWorld(t)

	w.handle("empty.dat", nil)
	w.handle("cut.dat", voice[:300])
	w.handle("twice.dat", voice)
	w.handle("twice.dat", voice)
	w.repository.setRows("part.dat", 1)
	w.files.markers = append(w.files.markers, "part.dat")
	w.handle("part.dat", voice)

	kept := uint64(2)
	w.repository.rowsKeptByInsert = &kept
	w.handle("lost.dat", voice)
	w.repository.expect("gone.dat", records)
	w.service.Handle(context.Background(), "/incoming/gone.dat")

	for name, want := range map[string]string{
		"empty.dat": "the file is empty",
		"cut.dat":   "the file is cut short or damaged, nothing was loaded, 2 records could be read",
		"twice.dat": "a file with this name was already loaded: 3 rows are in cdr_test",
		"part.dat":  "an earlier load stopped part way: 1 of 3 rows are in cdr_test",
		"lost.dat":  "2 rows are in cdr_test after the insert, 3 were sent",
		"gone.dat":  "the file cannot be read: permission denied",
	} {
		if got := w.failedReason(name); got != want {
			t.Errorf("%s: reason = %q, want %q", name, got, want)
		}
	}
}

func TestTheOutageMailNamesWhatWentWrong(t *testing.T) {
	w := newWorld(t)

	w.repository.isDown = true
	w.handle("a.dat", voice)

	body := w.notifier.bodies[0]

	wantContains(t, body, "a.dat could not be loaded and stays in /incoming")
	wantContains(t, body, "connection refused")
	wantContains(t, body, "tried again every 10 seconds")
}

func TestAFileThatCannotBeMovedIsNotTriedAgain(t *testing.T) {
	w := newWorld(t)

	w.files.cannotMove = true

	_, err := w.handle("a.dat", voice)

	if err == nil || errdef.IsUnavailable(err) {
		t.Fatalf("got %v, want an error that is not unavailable", err)
	}

	wantContains(t, err.Error(), "disk is full")
}

func TestARefusalByClickhouseKeepsTheFileWaitingAndIsNamedInTheMail(t *testing.T) {
	w := newWorld(t)

	w.repository.refuses = true

	_, err := w.handle("a.dat", voice)
	wantUnavailable(t, err)

	if len(w.files.failed) != 0 {
		t.Error("the file must not go to failed")
	}

	w.wantSubjects("CDR files are waiting, ClickHouse refused the request")
	wantContains(t, w.notifier.bodies[0], "Authentication failed")
}

func TestAMarkerThatCannotBeWrittenIsNamedAsAFolderProblem(t *testing.T) {
	w := newWorld(t)

	w.files.cannotMark = true
	w.handle("a.dat", voice)

	w.wantSubjects("CDR files are waiting, the incoming folder cannot be written")
}

func TestEverythingStillWorksWithNoNotifier(t *testing.T) {
	repository := &inMemoryRepository{}
	files := &inMemoryFiles{}
	service := NewIngestService(repository, files, nil, 10*time.Second)

	files.add("a.dat", voice[:300])

	outcome, err := service.Handle(context.Background(), "/incoming/a.dat")
	if err != nil {
		t.Fatal(err)
	}

	want := domain.Rejection{Kind: domain.CutShort, Records: 2}

	if outcome.Rejection == nil || *outcome.Rejection != want || len(files.failed) != 1 {
		t.Errorf("got %+v, failed %d", outcome.Rejection, len(files.failed))
	}
}
