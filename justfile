client := "docker compose run --rm client sh -c 'clickhouse-client --host \"$CLICKHOUSE_HOST\" --user \"$CLICKHOUSE_USER\" --password \"$CLICKHOUSE_PASSWORD\" --database \"$CLICKHOUSE_DB\" \"$@\"' sh"

# List the commands
default:
    @just --list --unsorted

# Start ClickHouse, Mailpit and the watcher that loads new files
up:
    docker compose up -d

# Parse a file from data/ into SQL, for example: just parse myfile.txt
parse file:
    docker compose run --rm parser "{{file}}"

# Send a parsed SQL file to ClickHouse, for example: just load myfile.txt.sql
load file:
    docker compose run --rm client /opt/cdr_parser/load.sh "{{file}}"

# Count the rows loaded for each record type
count table="cdrtable_082021":
    @{{client}} --query "SELECT recordtype, count() AS rows FROM \`{{table}}\` GROUP BY recordtype ORDER BY recordtype FORMAT PrettyCompact"

# Open a ClickHouse prompt to run your own queries
sql:
    @{{client}}

# Watch what the watcher is doing (Ctrl+C to stop)
logs:
    docker compose logs -f watcher

# Pass every file put in data/outbox on to the incoming folder, slowly, like a real transfer (Ctrl+C to stop)
sender:
    @mkdir -p data/outbox
    docker compose run --rm sender

# Run the tests
test:
    go test ./...

# Check the code with go vet and gofmt
lint:
    go vet ./...
    @test -z "$(gofmt -l .)" || { gofmt -l .; exit 1; }

# Build the parser on this machine without Docker
build:
    go build -o bin/cdr_parser ./cmd/cdr_parser

# Run the watcher in Docker with air: after every edit it runs the tests, builds and starts again
dev:
    docker compose stop watcher
    docker compose up dev

# The same, building the dev image again first (after a change to go.mod)
dev-build:
    docker compose stop watcher
    docker compose up --build dev
