#!/bin/bash
# T3 Code runs this instead of claude. It replaces the prompt T3 Code adds with AGENTS_T3_CODE.md and turns off its tools.
set -euo pipefail

# T3 Code starts without the user's shell, so load the dotsys env files here.
eval "$(dotsh init bash --home "$(dirname "$0")/../../.dotsys")"

case " $* " in
  *" --input-format stream-json "*) ;;
  *) exec claude "$@" ;;
esac

prompt="$(dirname "$0")/../AGENTS_T3_CODE.md"
IFS= read -r first
first=$(jq -c --rawfile prompt "$prompt" \
  'if .request.subtype == "initialize" then .request.appendSystemPrompt = $prompt else . end' <<<"$first")

exec claude --disallowedTools=mcp__t3-code "$@" < <(printf '%s\n' "$first"; exec cat)
