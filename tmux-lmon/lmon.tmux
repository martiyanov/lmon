#!/usr/bin/env bash
# TPM entry point for lmon: optional status-line segment and prefix popup.
CURRENT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

get_tmux_option() {
  local value
  value="$(tmux show-option -gqv "$1" 2>/dev/null || true)"
  if [ -z "$value" ]; then
    printf '%s' "$2"
  else
    printf '%s' "$value"
  fi
}

key="$(get_tmux_option '@lmon-key' 'l')"
width="$(get_tmux_option '@lmon-popup-width' '90%')"
height="$(get_tmux_option '@lmon-popup-height' '80%')"
command="$(get_tmux_option '@lmon-command' 'lmon --interval 1')"

tmux bind-key -N "lmon: system pulse" "$key" \
  display-popup -E -w "$width" -h "$height" -T " lmon " "$command"

status="$(get_tmux_option '@lmon-status' 'off')"
if [ "$status" = "on" ]; then
  current="$(tmux show-option -gqv status-right 2>/dev/null || true)"
  if [[ "$current" != *"#(lmon --once --cols=NGMC)"* ]]; then
    tmux set-option -ga status-right ' #(lmon --once --cols=NGMC)'
  fi
fi
