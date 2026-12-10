#!/bin/bash
set -euo pipefail

# Control-group mode must be set up before the worker starts; if it fails, exit
# so the pod never runs with --cg against a missing cgroup (which would fail
# every submission). Values match Go's strconv.ParseBool, as configs.env reads it.
case "${ISOLATE_CGROUP:-}" in
	1 | t | T | true | TRUE | True) /usr/local/bin/cg-setup.sh ;;
esac

exec /app/worker "$@"
