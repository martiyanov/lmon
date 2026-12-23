# lmon — system pulse for Omarchy

A small Omarchy shell plugin that puts lmon in the bar and opens a compact
lmon-style popup on click. It is intentionally thin: lmon remains the source
of truth.

- bar: configured lmon columns; **CPU and MEM by default**;
- bar styles: `text` (CPU 27%  MEM 58%) or `blocks` (3-cell mini gauges);
- popup: compact lmon grid from the same measurement — no second polling loop;
- actions: **Open lmon TUI** (or Enter), **Escape** closes;
- bar item order and popup columns are configurable.

Public repository: [martiyanov/omarchy-lmon](https://github.com/martiyanov/omarchy-lmon).
Marketplace listing is submitted at [issue #19306](https://github.com/omacom/omarchy-plugin-marketplace/issues/19306).

## Dependencies

- [lmon](https://github.com/martiyanov/lmon) installed in `PATH` (the Omarchy
  package build is prepared in https://github.com/martiyanov/lmon/tree/main/omarchy-pkg/lmon).
- Omarchy 4.5+ with Quickshell shell plugins.

## Install from git

```sh
omarchy plugin add https://github.com/martiyanov/omarchy-lmon.git --enable
```

## Remove

```sh
omarchy plugin remove io.github.martiyanov.lmon
```

Or use **Super + Space → Setup → Plugins**.

## Settings

Settings are Omarchy's own per-widget settings, stored inline in
`~/.config/omarchy/shell.json` under the `bar.layout.right` entry with
`"id": "io.github.martiyanov.lmon"`. Change them live with the official
command:

```sh
omarchy bar set io.github.martiyanov.lmon style blocks
omarchy bar set io.github.martiyanov.lmon items CLM
omarchy bar set io.github.martiyanov.lmon cols NGLMTC
omarchy bar set io.github.martiyanov.lmon interval 5
omarchy bar get io.github.martiyanov.lmon style
```

| Key | Default | Meaning |
|-----|---------|---------|
| `items` | `CM` | lmon column letters shown in the bar (e.g. `CM`, `CLM`, `CMN`). Default is **CPU + memory**. `L` is load average, optional. |
| `style` | `text` | `text` = `CPU 27%  MEM 58%`; `blocks` = 3-cell fill gauge per percentage column, e.g. `C ██░  M ██░`. |
| `cols` | `NGLMTC` | lmon columns shown in the popup, e.g. `NGLMTC` = network, gateway, load, memory, CPU temperature, CPU. |
| `interval` | `5` | Poll interval in seconds (1–60). |

The plugin requests the union of `cols` and `items` once per interval, so the
bar and popup share one measurement. Styles:

- `text` — exact numbers, colored by lmon state;
- `blocks` — filled/empty rectangular cells for percentage columns (`C`, `M`,
  `S`, `U`, `I`, `P`, `B`, `F`); other columns fall back to a compact number.
  Fill length is the value, color is the state;
- `compact` is intentionally not included in v1.1 — it was too close to
  `blocks` and added another branch to maintain.

Colors follow lmon's actual JSON states: `ok`, `warning`, `critical`,
`no_sensor`, `no_reply`, `blank`. If lmon fails, times out, or returns invalid
JSON, the old values are cleared and the widget shows `·` with a diagnostic
tooltip.

Example canonical `shell.json` fragment:

```json
"right": [
  { "id": "io.github.martiyanov.lmon", "style": "text", "items": "CM" }
]
```

**Super + Space → Setup → Plugins** enables/disables the plugin and adds it.
Per-widget options are changed with `omarchy bar set` or by editing
`~/.config/omarchy/shell.json`; there is no separate settings window.

## JSON contract check

```sh
./check-contract.sh
```

The plugin expects `time`, `exit_code` and `columns[].{id,head,value,state}`
from `lmon --once --json --no-hints`. No ANSI output is parsed.

## Compatibility

Omarchy 4.5/4.6 (Quattro). Check with:

```sh
omarchy-shell shell rescanPlugins
omarchy plugin list --json
qs log -p "$OMARCHY_PATH/shell" --tail 100
```

See `../OMARCHY.md` for the research notes and checklist.

## License

MIT. See [LICENSE](LICENSE).
