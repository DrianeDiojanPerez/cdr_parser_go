# cdr_parser_go

This project turns CDR files into SQL inserts and loads them into ClickHouse. It reads raw binary CDR files directly, and also text dumps of them.

- [Parse a file](#parse-a-file)
- [ClickHouse](#clickhouse)
- [Mail](#mail)
- [Run without Docker](#run-without-docker)
- [Ports](#ports)
- [Docs](#docs)

## Parse a file

Put the CDR file in the `data` folder, then:

```
just parse myfile.txt
```

The SQL file and the skip report are left next to the input. This starts ClickHouse and Mailpit too, but nothing is sent to them. Every `just` command also works with `make`.

## ClickHouse

`just up` starts ClickHouse and the watcher. The watcher loads every file put in `data/incoming`.

```
cp .env.example .env
just up
```

Put your own password in `.env` before the first `just up`. To send a parsed file to it:

```
just load myfile.txt.sql
```

## Mail

Mailpit is a test inbox. `just up` starts it, and the inbox page is at http://localhost:8026. It catches every mail and sends none out. The watcher mails `MAIL_TO` when a file has a problem. For real mail, point `MAIL_HOST`, `MAIL_PORT` and `MAIL_TLS` in `.env` at your mail server.

## Run without Docker

```
go build -o bin/cdr_parser ./cmd/cdr_parser
./bin/cdr_parser input.txt output.sql
```

With no arguments it watches the incoming folder. Ctrl+C stops it after the files that are being loaded are finished.

## Work on the code

```
just dev
```

This runs the watcher in Docker with [air](https://github.com/air-verse/air). After every edit to a Go file it runs the tests, builds the parser and starts it again. If a test fails, the last good build keeps running until the tests pass. It stops the normal watcher first, so two watchers never share the incoming folder. `just up` brings the normal one back.

## Ports

The ClickHouse page is on port 8124 and the Mailpit page on 8026. Change them with `CLICKHOUSE_HTTP_PORT` and `MAILPIT_PORT` in `.env`.

## Docs

- [How it is built](docs/how-it-is-built.md): the folders, the interfaces and the goroutines
