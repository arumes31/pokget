#!/bin/sh
# Record the Go reference app's HTTP behaviour into rust/app-cases (run in the harness image).
set -e
export PGHOST=db PGUSER=harness PGPASSWORD=harness-only-password PGDATABASE=rcard_harness
rust-anything app record /work --http --inputs /harness/inputs.jsonl --no-traps \
  --ready "GET /health/ready" --ready-timeout 120 \
  --db-reset /harness/reset.sh --db-dump /harness/dump.sh --effects smtp \
  --normalize 'csrf=([A-Za-z0-9+/_-]|&#43;){60,}={0,2}' --normalize 'assetver=v=[0-9]{6,}' --normalize 'httpdate=[A-Z][a-z]{2}, [0-9]{2} [A-Z][a-z]{2} [0-9]{4} ([0-9:]{8}|\[[.][.]\]) GMT' --normalize uuids --normalize timestamps \
  -- "${APP_CMD:-/harness/run-go.sh}"
