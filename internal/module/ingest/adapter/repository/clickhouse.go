package repository

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	cdr "cdr_parser_go/internal/module/cdr/core/domain"
	"cdr_parser_go/internal/module/ingest/core/domain"
	"cdr_parser_go/internal/module/ingest/core/ports"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type clickhouseCdrRepository struct {
	db          driver.Conn
	table       string
	quotedTable string
}

func isPlainName(table string) bool {
	if table == "" {
		return false
	}

	for _, letter := range []byte(table) {
		isLetter := letter >= 'a' && letter <= 'z' || letter >= 'A' && letter <= 'Z'
		isDigit := letter >= '0' && letter <= '9'

		if !isLetter && !isDigit && letter != '_' {
			return false
		}
	}

	return true
}

// The table name goes into the statements as text, so anything that could
// end the quoted name early is refused.
func NewClickhouseCdrRepository(db driver.Conn, table string) (ports.CdrRepository, error) {
	if !isPlainName(table) {
		return nil, &domain.InvalidTableNameError{Table: table}
	}

	return &clickhouseCdrRepository{
		db:          db,
		table:       table,
		quotedTable: "`" + table + "`",
	}, nil
}

// A network error or a timeout says nothing about the request itself. Any
// other error is the server or the library turning the request down.
func (r *clickhouseCdrRepository) failed(what string, err error) error {
	text := fmt.Sprintf("cannot %s %s: %v", what, r.table, err)

	var network net.Error

	isNetwork := errors.As(err, &network) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled)

	if isNetwork {
		return &domain.DatabaseUnreachableError{Text: text}
	}

	return &domain.DatabaseRefusedError{Text: text}
}

func (r *clickhouseCdrRepository) Table() string {
	return r.table
}

func (r *clickhouseCdrRepository) CreateTableIfMissing(ctx context.Context) error {
	names := strings.Split(cdr.Columns, ",")
	columns := make([]string, len(names))

	for at, name := range names {
		columns[at] = "`" + strings.TrimSpace(name) + "` String"
	}

	statement := fmt.Sprintf(
		"CREATE TABLE IF NOT EXISTS %s (%s) ENGINE = MergeTree ORDER BY (recordtype, recordopeningtime)",
		r.quotedTable,
		strings.Join(columns, ", "),
	)

	if err := r.db.Exec(ctx, statement); err != nil {
		return r.failed("create the table", err)
	}

	return nil
}

func (r *clickhouseCdrRepository) RowsOfFile(ctx context.Context, filename string) (uint64, error) {
	statement := fmt.Sprintf("SELECT count() FROM %s WHERE filename = ?", r.quotedTable)

	var rows uint64

	if err := r.db.QueryRow(ctx, statement, filename).Scan(&rows); err != nil {
		return 0, r.failed(fmt.Sprintf("count the rows of %s in", filename), err)
	}

	return rows, nil
}

func (r *clickhouseCdrRepository) Insert(ctx context.Context, rowBinary []byte) error {
	columns, err := cdr.ColumnsFromRowBinary(rowBinary)
	if err != nil {
		return r.failed("insert into", err)
	}

	// ClickHouse gathers small inserts and writes them together, which
	// keeps a pile of small files from making too many parts. Waiting for
	// that write is what makes the row count right after the insert true.
	ctx = clickhouse.Context(ctx, clickhouse.WithAsync(true))

	statement := fmt.Sprintf("INSERT INTO %s (%s)", r.quotedTable, cdr.Columns)

	batch, err := r.db.PrepareBatch(ctx, statement)
	if err != nil {
		return r.failed("insert into", err)
	}

	defer batch.Close()

	for at, values := range columns {
		if err := batch.Column(at).Append(values); err != nil {
			return r.failed("insert into", err)
		}
	}

	if err := batch.Send(); err != nil {
		return r.failed("insert into", err)
	}

	return nil
}
