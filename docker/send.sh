#!/bin/sh
set -eu

outbox=/outbox
incoming=/incoming
speed="${SEND_KB_PER_SECOND:-512}"

say() {
    echo "$(date +%T) $*"
}

send() {
    name=$1
    source="$outbox/$name"
    target="$incoming/$name"
    size=$(stat -c %s "$source")

    say "sending $name ($size bytes)"

    if [ "$speed" -eq 0 ]; then
        cp "$source" "$target"
    else
        chunks=$(( (size + speed * 1024 - 1) / (speed * 1024) ))

        # The target is opened once and stays open until the last piece, the
        # way a real transfer writes it. The parser only gets its close event
        # at the very end.
        {
            sent=0
            while [ "$sent" -lt "$chunks" ]; do
                dd bs=1024 count="$speed" 2>/dev/null
                sent=$((sent + 1))
                if [ "$sent" -lt "$chunks" ]; then
                    sleep 1
                fi
            done
        } < "$source" > "$target"
    fi

    if [ -e "$target" ] && [ "$(stat -c %s "$target")" != "$size" ]; then
        say "FAILED $name, the copy is not the same size, it stays in the outbox"
        return
    fi

    mv "$source" "$outbox/sent/$name"
    say "sent $name"
}

mkdir -p "$outbox/sent"

if [ "$speed" -eq 0 ]; then
    say "watching data/outbox, sending at full speed"
else
    say "watching data/outbox, sending at $speed KB per second"
fi

while true; do
    now=$(date +%s)

    ls -1tr "$outbox" | while IFS= read -r name; do
        source="$outbox/$name"

        case "$name" in
            .*) continue ;;
        esac

        if [ ! -f "$source" ]; then
            continue
        fi

        # A file changed in the last two seconds may still be on its way
        # into the outbox.
        if [ $((now - $(stat -c %Y "$source"))) -lt 2 ]; then
            continue
        fi

        send "$name"
    done

    sleep 1
done
