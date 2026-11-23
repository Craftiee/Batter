#!/usr/bin/env bash
# check-listings.sh — poll every PR/MR in watchlist.txt and report the ones
# that changed state (OPEN -> MERGED/CLOSED) since the last run.
#
# Durable by design: depends only on `gh` + `osascript`, so it runs from a
# launchd agent forever, with no Claude session required. When it IS run from
# inside a Claude cron job, Claude reads the "CHANGES:" lines on stdout and
# sends a Claude Code push on top of the native notification.
#
# Usage: check-listings.sh [watchlist.txt]
#   exit 0 always (so launchd never backs it off); changes go to stdout + a
#   macOS notification + the log.
set -u

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WATCH="${1:-$HERE/watchlist.txt}"
STATE_DIR="${PENTESTSWARM_MONITOR_DIR:-$HOME/.pentestswarm/listing-monitor}"
STATE="$STATE_DIR/state.tsv"
LOG="$STATE_DIR/monitor.log"
mkdir -p "$STATE_DIR"
touch "$STATE"

log() { printf '%s %s\n' "$(date '+%Y-%m-%d %H:%M')" "$1" >>"$LOG"; }
notify() { # title, message
  command -v osascript >/dev/null 2>&1 && \
    osascript -e "display notification \"$2\" with title \"$1\" sound name \"Glass\"" >/dev/null 2>&1
}

if ! command -v gh >/dev/null 2>&1; then
  log "ERROR: gh not found on PATH; cannot check."; exit 0
fi

changed=0
tmp_state="$(mktemp)"
while IFS= read -r url; do
  url="${url%%#*}"; url="$(echo "$url" | tr -d '[:space:]')"
  [ -z "$url" ] && continue
  # OPEN / MERGED / CLOSED
  new="$(gh pr view "$url" --json state --jq '.state' 2>/dev/null)"
  [ -z "$new" ] && new="UNKNOWN"
  old="$(grep -F "$url	" "$STATE" 2>/dev/null | head -1 | cut -f2)"
  printf '%s\t%s\n' "$url" "$new" >>"$tmp_state"
  if [ -n "$old" ] && [ "$old" != "$new" ] && [ "$new" != "UNKNOWN" ]; then
    changed=$((changed+1))
    line="$url: $old -> $new"
    echo "CHANGE: $line"
    log "CHANGE $line"
    notify "Pentest-Swarm listing: $new" "$url"
  fi
done < "$WATCH"

mv "$tmp_state" "$STATE"
if [ "$changed" -eq 0 ]; then
  log "no changes ($(grep -cvE '^\s*($|#)' "$WATCH") watched)"
  echo "CHANGES: none"
else
  echo "CHANGES: $changed"
  notify "Pentest-Swarm: $changed listing update(s)" "See $LOG"
fi
exit 0
