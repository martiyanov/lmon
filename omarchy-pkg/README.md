# lmon для Omarchy Package Repository

Готовый рецепт для PR в [omacom/omarchy-pkgs](https://github.com/omacom/omarchy-pkgs):
скопировать `lmon/` в `pkgbuilds/lmon/` и открыть PR из ветки репозитория.

- `PKGBUILD` — релизные Linux-архивы `lmon_linux_amd64.tar.gz` и
  `lmon_linux_arm64.tar.gz`, pinned `v1.57.1`, sha256.
- `.omarchy/package.json` — `release_ring: fast`, upstream watch на
  GitHub-релизы `martiyanov/lmon`.

Проверки перед PR:

```sh
# В клоне omarchy-pkgs
bin/add-package lmon --local --scaffold
# затем перенести/сверить файлы из этого каталога
python helpers/upstream-watch.py check pkgbuilds/lmon
tests/pinned-sources.sh
# сборка по README репозитория (Docker/Podman/Arch)
```

После ревью пакет будет доступен через **Install → Package**.
