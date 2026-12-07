#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
go build -o bin/config-translator ./src
mkdir -p out
for name in server sensor game; do
    printf '\n--- %s ---\n' "$name"
    ./bin/config-translator -output "out/$name.json" < "examples/$name.conf"
    cat "out/$name.json"
done
printf '\n--- ошибка синтаксиса ---\n'
status=0
printf '{ port = 8080 }' | ./bin/config-translator -output out/invalid.json || status=$?
if [ "$status" -ne 1 ]; then
    echo "ожидался код возврата 1, получен $status" >&2
    exit 1
fi
