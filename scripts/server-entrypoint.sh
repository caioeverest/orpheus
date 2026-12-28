#!/bin/sh
set -eu

if [ "$#" -eq 0 ]; then
  /app/orpheus-server migrator up
  set -- serve
fi

exec /app/orpheus-server "$@"
