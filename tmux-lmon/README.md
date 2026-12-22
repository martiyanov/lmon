# lmon for tmux

A small [TPM](https://github.com/tmux-plugins/tpm) plugin for
[lmon](https://github.com/martiyanov/lmon).

## Install

Add to `~/.tmux.conf`:

```tmux
set -g @plugin 'martiyanov/lmon-tmux'
```

Reload tmux and press `prefix + I` (TPM install), then `prefix + l` to open
lmon in a centred popup.

## Options

```tmux
set -g @lmon-key 'l'                 # prefix key
set -g @lmon-command 'lmon --interval 1'
set -g @lmon-popup-width '90%'
set -g @lmon-popup-height '80%'
```

Optional status-line segment (off by default because ping can take seconds):

```tmux
set -g @lmon-status 'on'
```

It appends `#(lmon --once --cols=NGMC)` to `status-right`. tmux runs that
command only as often as `status-interval`; use a small set of columns and
replace `NGMC` with the columns you want.

## Remove

Remove the `@plugin` line, press `prefix + alt + u` in TPM, or reload tmux.

The plugin only starts lmon on demand. It does not require root or write
files.

## License

MIT. See [LICENSE](LICENSE).
