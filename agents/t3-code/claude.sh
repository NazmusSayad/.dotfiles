#!/bin/bash
# T3 Code runs this instead of claude. It replaces the prompt T3 Code adds with AGENTS_T3_CODE.md.
set -euo pipefail

case " $* " in
  *" --input-format stream-json "*) ;;
  *) exec claude "$@" ;;
esac

prompt="$(dirname "$0")/../AGENTS_T3_CODE.md"
IFS= read -r first
first=$(jq -c --rawfile prompt "$prompt" \
  'if .request.subtype == "initialize" then .request.appendSystemPrompt = $prompt else . end' <<<"$first")

# Hide every T3 Code tool except html_preview and html_render. Claude can only block names, so this blocks every first letter but h.
exec claude --disallowedTools mcp__t3-code__{{a..g},{i..z}}\* "$@" < <(printf '%s\n' "$first"; exec cat)
