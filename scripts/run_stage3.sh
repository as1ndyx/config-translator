#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
project_dir=$(pwd)
./scripts/run_stage2.sh
for name in server sensor game; do
    cmp "out/stage2/$name.json" "tests/testdata/$name.json"
done
mkdir -p out/stage3
(
    cd out/stage3
    "$project_dir/run.sh" -output "result with spaces.json" < "$project_dir/examples/stage2/server.conf"
)
cmp "out/stage3/result with spaces.json" tests/testdata/server.json
printf '\nЭтап 3: эталонный JSON и запуск run.sh из другого каталога проверены.\n'
printf 'Все три этапа завершены.\n'
