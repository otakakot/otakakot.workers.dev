#!/usr/bin/env bash
set -euo pipefail

node scripts/generate-wrangler.mjs

wrangler d1 migrations apply DB --remote --force

wrangler deploy
