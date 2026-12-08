CLIENT = docker compose run --rm client sh -c 'clickhouse-client --host "$$CLICKHOUSE_HOST" --user "$$CLICKHOUSE_USER" --password "$$CLICKHOUSE_PASSWORD" --database "$$CLICKHOUSE_DB" "$$@"' sh
TABLE ?= cdrtable_082021

.DEFAULT_GOAL := help

.PHONY: help
help:
	@echo "cdr_parser_go: turns CDR text dumps into SQL inserts"
	@echo ""
	@echo "  make up      start ClickHouse, Mailpit and the watcher that loads new files"
	@echo "  make parse   parse a file from data/ into SQL (FILE=myfile.txt)"
	@echo "  make load    send a parsed SQL file to ClickHouse (FILE=myfile.txt.sql)"
	@echo "  make count   count the rows loaded for each record type (TABLE=)"
	@echo "  make sql     open a ClickHouse prompt to run your own queries"
	@echo "  make logs    watch what the watcher is doing (Ctrl+C to stop)"
	@echo "  make sender  pass files from data/outbox on to the incoming folder, like a real transfer"
	@echo "  make test    run the tests"
	@echo "  make lint    check the code with go vet and gofmt"
	@echo "  make build   build the parser on this machine without Docker"
	@echo "  make dev     run the watcher in Docker with air: test, build and start again after every edit"

.PHONY: up
up:
	@docker compose up -d

.PHONY: parse
parse:
	@test -n "$(FILE)" || { echo "Give the file name, for example: make parse FILE=myfile.txt"; exit 1; }
	@docker compose run --rm parser "$(FILE)"

.PHONY: load
load:
	@test -n "$(FILE)" || { echo "Give the file name, for example: make load FILE=myfile.txt.sql"; exit 1; }
	@docker compose run --rm client /opt/cdr_parser/load.sh "$(FILE)"

.PHONY: count
count:
	@$(CLIENT) --query "SELECT recordtype, count() AS rows FROM \`$(TABLE)\` GROUP BY recordtype ORDER BY recordtype FORMAT PrettyCompact"

.PHONY: sql
sql:
	@$(CLIENT)

.PHONY: logs
logs:
	@docker compose logs -f watcher

.PHONY: sender
sender:
	@mkdir -p data/outbox
	@docker compose run --rm sender

.PHONY: test
test:
	@go test ./...

.PHONY: lint
lint:
	@go vet ./...
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }

.PHONY: build
build:
	@go build -o bin/cdr_parser ./cmd/cdr_parser

.PHONY: dev
dev:
	@docker compose stop watcher
	@docker compose up dev
