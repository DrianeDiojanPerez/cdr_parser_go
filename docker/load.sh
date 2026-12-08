#!/bin/sh
set -eu

if [ "$#" -ne 1 ]; then
    echo "usage: load <sql-file inside the data folder>" >&2
    exit 1
fi

sql_file="/data/$1"
default_table="cdrtable_082021"

run_clickhouse() {
    clickhouse-client \
        --host "${CLICKHOUSE_HOST:-localhost}" \
        --user "$CLICKHOUSE_USER" \
        --password "$CLICKHOUSE_PASSWORD" \
        --database "$CLICKHOUSE_DB" \
        "$@"
}

expected="$(grep -c "^Insert into " "$sql_file" || true)"

if [ "$expected" -eq 0 ]; then
    echo "no records to load"
    exit 0
fi

# The SQL file holds one insert per record, and ClickHouse is slow and makes
# one data part per insert when fed that way. Every line starts with the same
# "Insert into ... values " text, so that text is cut off and the rows are sent
# together as a single insert.
first_line="$(head -n 1 "$sql_file")"
insert_head="${first_line%% values *} values "
table="${insert_head#Insert into }"
table="${table%% *}"

count_rows() {
    run_clickhouse --query "SELECT count() FROM \`$table\`"
}

run_clickhouse --queries-file /opt/cdr_parser/create_table.sql
run_clickhouse --query "CREATE TABLE IF NOT EXISTS \`$table\` AS \`$default_table\`"

rows_before="$(count_rows)"

cut -c "$((${#insert_head} + 1))-" "$sql_file" \
    | sed 's/;$//' \
    | run_clickhouse --query "${insert_head% values } FORMAT Values"

loaded="$(($(count_rows) - rows_before))"

if [ "$loaded" -ne "$expected" ]; then
    echo "loaded $loaded rows into $table but the SQL file has $expected" >&2
    exit 1
fi

echo "$loaded rows loaded into $table"
