# How it is built

Each module has a `core` with the rules and an `adapter` with the code that touches the outside world.

```
cmd/cdr_parser/main.go      reads the arguments, starts one-file mode or the watcher
internal/
  command/                  the arguments
  config/                   the settings from .env
  provider/                 builds the shared things once: ClickHouse connection, mailer
  database/                 opens the ClickHouse connection
  adapter/logger/           one JSON log file per day
  shared/
    errdef/                 errors with a code, 1008 means "try again later"
    env/                    reads and checks environment values
    emailer/                sends mail over SMTP
    folderevents/           reads the Linux file events of a folder
    mount/                  tells a local folder from a network one
    files/                  copy, move and free-name helpers for files
    ber/                    reads BER tags, lengths and values, knows nothing about CDRs
  testcdr/                  builds the binary CDR files the tests read, only tests import it
  module/
    cdr/                    turns the bytes of one file into SQL and rows
      core/domain/          Record, Report, Parsed, the column list
      core/service/         ParseCdrFile, and the text and binary readers under it
      adapter/file/         one-file mode: read a file, write the SQL and the report
    ingest/                 loads files into ClickHouse without end
      core/domain/          the errors and the outcome of one file
      core/ports/           the interfaces: CdrRepository, FileStore, Notifier, IngestService
      core/service/         the rules for one file, knows only the interfaces
      adapter/repository/   CdrRepository on ClickHouse
      adapter/storage/      FileStore on the disk
      adapter/notifier/     Notifier on the mailer
      adapter/watcher/      watches the incoming folder
      ingest.go, service.go puts the adapters into the service
```

## The interfaces

`core/service` never imports an adapter. It gets a `CdrRepository`, a `FileStore` and a `Notifier` and only calls those. The tests of the service give it in-memory ones from `in_memory_test.go`, so they need no ClickHouse, no disk and no mail server. Because that file ends in `_test.go` it is never part of the program.

## Goroutines

There are two places with goroutines.

**Parsing one file.** `ParseCdrFile` cuts the decoded text at every 256th record and gives the pieces to one goroutine per CPU core. The results are joined in order, so the output is the same as on one core. A test checks that.

**Watching the folder.** `watcher.Run` starts `PARALLEL_FILES` worker goroutines that take file paths from a channel. One more goroutine, the loop in `hand`, owns the list of waiting files and the list of files being loaded. It is the only one that touches them, so there is no lock. It waits in one `select` for:

- a folder event,
- a worker that finished a file,
- a tick, to see which files have been quiet for long enough,
- the stop signal.

On Ctrl+C or `docker stop` the loop hands out no more files, the workers finish the files they have, and the program ends.

## When a file counts as complete

On a local disk Linux tells the watcher when a file is created, written, closed, renamed or removed. The `shared/folderevents` package reads those events. A file is taken when its writer has closed it and it then stays unchanged for `INCOMING_QUIET_SECONDS`. A transfer that stops for a while in the middle keeps the file open, so the file is not taken early.

A writer that dies without closing its file would block it forever. So a file that is still open is taken anyway after 30 times the quiet time with no change, and the log says so.

A network folder (NFS, SMB, sshfs) gives no events. There the watcher lists the folder every `INCOMING_QUIET_SECONDS` and takes a file when its size has stayed the same for 6 times that long.

The watcher runs on Linux only, because the events and the mount table check are Linux ones.

## Libraries

| For | Library |
|---|---|
| Logs | `log/slog` (in Go itself) |
| Arguments | `flag` (in Go itself) |
| `.env` file | `github.com/joho/godotenv` |
| Mail | `gopkg.in/mail.v2` |
| Folder events | `golang.org/x/sys/unix`, to read the Linux file events (inotify) |
| ClickHouse | `github.com/ClickHouse/clickhouse-go/v2` |

The BER decoder, the text reader and the mount table check are written by hand.

The parser builds the rows in the ClickHouse `RowBinary` format. The ClickHouse library has no way to send that block as it is, so the loader splits it back into columns and sends the values column by column.
