#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
go build -o bin/config-translator ./src
mkdir -p out/stage2
for name in server sensor game; do
    printf '\n--- %s: константы ---\n' "$name"
    ./bin/config-translator -output "out/stage2/$name.json" < "examples/stage2/$name.conf"
    ./bin/config-translator -output "out/stage2/$name-base.json" < "examples/$name.conf"
    cmp "out/stage2/$name.json" "out/stage2/$name-base.json"
    cat "out/stage2/$name.json"
done

# expect_error проверяет код, диагностику и сохранность предыдущего результата.
expect_error() {
    file=$1
    target=out/stage2/preserved.json
    printf '\n--- %s ---\n' "$file"
    printf '{}\n' > "$target"
    cp "$target" out/stage2/expected.json
    status=0
    ./bin/config-translator -output "$target" < "$file" \
        > out/stage2/stdout.txt 2> out/stage2/stderr.txt || status=$?
    cat out/stage2/stderr.txt
    test "$status" -eq 1
    test ! -s out/stage2/stdout.txt
    grep -q 'ошибка:' out/stage2/stderr.txt
    cmp "$target" out/stage2/expected.json
}

for file in examples/stage2/errors/*.conf; do
    expect_error "$file"
done
printf '\nЭтап 2: все проверки демонстрации пройдены.\n'
