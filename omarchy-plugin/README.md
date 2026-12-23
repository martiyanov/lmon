# lmon — system pulse for Omarchy

A small Omarchy shell plugin that puts lmon in the bar and opens a compact
lmon-style popup on click. It is intentionally thin: lmon remains the source
of truth.

- bar: **two graphical 5-segment gauges by default — CPU and MEM**;
- fill: each gauge fills bottom-up, 100% = every segment;
- hover: tooltip with the full name, value and state (`CPU: 27% (ok) — click for details`);
- click: compact lmon-style popup; **Escape** closes; **Enter** or the button opens the full lmon TUI;
- theme: colours, typography, corners, padding and bar size follow Omarchy's `Commons.Color` / `Style` tokens;
- no text labels in the bar in the default `blocks` style.

![lmon v1.2 in Try Omarchy 4.6: theme-aware gauges and themed popup](preview.png)

Public repository: [martiyanov/omarchy-lmon](https://github.com/martiyanov/omarchy-lmon).
Marketplace listing is submitted at [issue #19306](https://github.com/omacom/omarchy-plugin-marketplace/issues/19306).

## Dependencies

- [lmon](https://github.com/martiyanov/lmon) installed in `PATH` (the Omarchy
  package build is prepared in https://github.com/martiyanov/lmon/tree/main/omarchy-pkg/lmon).
- Omarchy 4.5+ with Quickshell shell plugins.
- For a working Linux `--once` CPU value, use lmon with the first sample fix
  (`lmon main`, commit `c2a8c29` or newer).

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
omarchy bar set io.github.martiyanov.lmon style text   # optional numeric style
omarchy bar set io.github.martiyanov.lmon style blocks # default graphical style
omarchy bar set io.github.martiyanov.lmon items CLM    # CPU, load average, memory
omarchy bar set io.github.martiyanov.lmon cols NGLMTC
omarchy bar set io.github.martiyanov.lmon interval 5
omarchy bar get io.github.martiyanov.lmon style
```

| Key | Default | Meaning |
|-----|---------|---------|
| `items` | `CM` | lmon column letters shown in the bar (for example `CM`, `CLM`, `CMN`). Default is **CPU + memory**. |
| `style` | `blocks` | `blocks` = graphical vertical gauges (default); `text` = optional numbers with names (`CPU 27%  MEM 58%`). |
| `cols` | `NGLMTC` | lmon columns shown in the popup, e.g. `NGLMTC` = network, gateway, load, memory, CPU temperature, CPU. |
| `interval` | `5` | Poll interval in seconds (1–60). |

The plugin requests the union of `cols` and `items` once per interval, so the
bar and popup share one measurement.

### Graphical bars (`style=blocks`, default)

Every item uses a five-segment vertical gauge, filled from the bottom to the
top. 100% fills all five segments; 0% leaves only the track visible. The
filled colour is the state colour from lmon: normal uses the theme
`accent`, warning uses `warning`, critical/no-reply uses `urgent`, and
no-sensor/blank uses `muted`. The track uses the theme foreground with low
alpha. No labels are drawn in the bar. Hover the gauge to get the expanded
text tooltip (`CPU: 27% (ok)`, `MEM: 58% (warning)`, etc.).

Percentage metrics (`C` CPU, `M` memory, `S` swap, `U` disk, `I` iowait,
`P` GPU, `B` battery, `F` fan) fill by percentage. For non-percentage
columns the gauge maps the lmon state to a rough level; use `style=text` if
you need an exact numeric value for those in the bar.

### Popup

The popup is intentionally small: a compact monospace grid with the columns
from `cols`, and a short **`lmon →`** button to launch the full TUI. Enter
also launches it, Escape closes. The popup uses the standard
`KeyboardPanel`, `Commons.Color.popups`, `Style.font`, `Style.cornerRadius`
and spacing tokens from Omarchy, so it follows the active theme. The
configuration hint was removed from the popup; this README is the source of
truth for settings.

Colours follow lmon's actual JSON states: `ok`, `warning`, `critical`,
`no_sensor`, `no_reply`, `blank`. `no_reply` is shown as `...` in red and
`no_sensor` as `·` in the muted theme colour. If lmon fails, times out, or
returns invalid JSON, old values are cleared and the gauge shows an empty
urgent-tinted track; the tooltip explains the error.

Example canonical `shell.json` fragment:

```json
"right": [
  { "id": "io.github.martiyanov.lmon", "style": "blocks", "items": "CM" }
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
