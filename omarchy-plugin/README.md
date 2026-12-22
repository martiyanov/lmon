# lmon — system pulse for Omarchy

A small Omarchy shell plugin that puts lmon in the bar and opens a detailed
panel on click. It is intentionally thin: lmon remains the source of truth.

- bar widget: worst state + CPU/MEM summary;
- panel: `lmon --once --json` rows with colors;
- button: open the full lmon TUI in the Omarchy terminal.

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

## JSON contract check

```sh
./check-contract.sh
```

The plugin expects `time`, `exit_code` and `columns[].{id,head,value,state}`
from `lmon --once --json --no-hints`. No ANSI output is parsed.

## Settings

- `cols` — lmon columns, default `NGCMTUS`.
- `interval` — poll interval in seconds, default `3`.

The plugin only runs `lmon --once --json --no-hints --cols ...`; it needs no
network credentials, privileged access, or shell configuration. The TUI button
uses the standard Omarchy floating-terminal launcher.

## Compatibility

Draft for Omarchy 4.5/4.6 (Quattro). Before submission, test with:

```sh
omarchy-shell shell rescanPlugins
omarchy plugin list --json
qs log -p "$OMARCHY_PATH/shell" --tail 100
```

See `../OMARCHY.md` for the research notes and checklist.

## License

MIT. See [LICENSE](LICENSE).
