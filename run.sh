#!/bin/sh
set -eu
project_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
(cd "$project_dir" && go build -o bin/config-translator ./src)
exec "$project_dir/bin/config-translator" "$@"
