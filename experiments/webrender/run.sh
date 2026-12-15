#!/bin/sh
# Loads dummy env (constants package panics without it) and runs the prototype.
set -a; . "$(dirname "$0")/proto.env"; set +a
exec /tmp/webrender "$@"
