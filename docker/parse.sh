#!/bin/sh
set -eu

if [ "$#" -eq 0 ]; then
    exec cdr_parser
fi

if [ "$#" -ne 1 ]; then
    echo "usage: parse <cdr-file inside the data folder>, or no argument to watch the incoming folder" >&2
    exit 1
fi

exec cdr_parser "$1" "$1.sql" --table "${TABLE_NAME:-cdrtable_082021}"
