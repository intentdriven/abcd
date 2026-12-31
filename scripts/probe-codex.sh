#!/bin/sh
# Probe the installed Codex version on your own sign-in and write its log into
# this checkout (itd-2612090324132384). Run it yourself, in your own terminal;
# it refuses inside an agent's session. --profile <name> and --model
# openai/<model> are optional; it asks for the model when none is given.
set -eu
cd "$(dirname "$0")/.."
exec go run ./cmd/codex-probe "$@"
