#!/usr/bin/env bash
set -euo pipefail

command -v lmon >/dev/null || { echo "lmon is not in PATH"; exit 1; }
json=$(lmon --once --json --no-hints) || true
python3 - "$json" <<'PY'
import json, sys
raw = sys.argv[1]
try:
    data = json.loads(raw)
except Exception as exc:
    raise SystemExit(f"invalid JSON: {exc}; raw={raw[:200]!r}")
assert isinstance(data.get("time"), str), "time must be a string"
assert isinstance(data.get("exit_code"), int), "exit_code must be an integer"
cols = data.get("columns")
assert isinstance(cols, list) and cols, "columns must be a non-empty array"
for c in cols:
    assert isinstance(c.get("id"), str), "column id"
    assert isinstance(c.get("head"), str), "column head"
    assert "value" in c, "column value"
    assert isinstance(c.get("state"), str), "column state"
print(f"lmon contract OK: {len(cols)} columns, error={bool(data.get('error'))}")
PY
