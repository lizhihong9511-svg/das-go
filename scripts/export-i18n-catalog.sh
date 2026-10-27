#!/bin/sh
set -eu
task_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$task_root"
task_service=${1:-all}
task_output=${2:-output/i18n-catalogs}
task_revision=${3:-}
task_check=${4:-}
if [ "$#" -gt 4 ] || { [ -n "$task_check" ] && [ "$task_check" != --check ]; }; then
    printf '%s\n' 'Usage: export-i18n-catalog.sh [all|service-code] [output-dir] [build-revision] [--check]' >&2
    exit 2
fi
set -- run ./tools/i18n-catalog -root . -update -output-dir "$task_output"
if [ "$task_service" = all ]; then
    set -- "$@" -all-services
else
    set -- "$@" -service "$task_service"
fi
if [ -n "$task_revision" ]; then set -- "$@" -build-revision "$task_revision"; fi
if [ "$task_check" = --check ]; then set -- "$@" -check; fi
exec go "$@"
