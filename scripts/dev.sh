#!/usr/bin/env bash
set -euo pipefail

rm -rf .wrangler/state/

set -a
source .env
set +a

node scripts/generate-wrangler.mjs

wrangler d1 migrations apply DB --local --force

wrangler dev
