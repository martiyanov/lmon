# Пакеты lmon для дистрибутивов

## Debian / Ubuntu

Корневой каталог `debian/` — исходный пакет для Debian (и базы для Ubuntu).

```sh
# из клона lmon
gbp buildpackage -us -uc       # или dpkg-buildpackage -us -uc
lintian lmon_1.57.4-1_amd64.changes
```

- Debian: [ITP/RFS](https://www.debian.org/devel/wnpp/) → загрузка на
  [mentors.debian.net](https://mentors.debian.net/) → ревью и спонсор.
- Ubuntu: новый пакет приходит из Debian; для быстрого тестирования —
  [PPA](https://launchpad.net/ubuntu/+ppas) через `dput`.
- Перед отправкой `Maintainer` уже содержит martiyanov@gmail.com; подпишите
  изменения GPG-ключом.

Нужны внешние аккаунты: Debian Salsa (`stef2k`, одобрен 25.12.2026),
Mentors и Launchpad.

Готовый текст ITP: `packaging/ITP-lmon.txt`.
Инструкция для PPA: `packaging/ubuntu-ppa.md`.

## Fedora / RHEL

`packaging/fedora/lmon.spec` собирается в Fedora 45 (`rpmbuild --rebuild`).
COPR-проект: https://copr.fedorainfracloud.org/coprs/stef2k/lmon/ —
build #11581348 для Fedora 44/45 x86_64+aarch64 **успешно собран** 23.12.2026;
пакет lmon 1.57.3 есть в primary metadata всех четырёх репозиториев.

Установка:
```sh
sudo dnf copr enable stef2k/lmon
sudo dnf install lmon
```

## Arch / Omarchy

- `packaging/aur/lmon-bin/PKGBUILD` — AUR-рецепт (бинарный релиз).
  Опубликовать: `git clone ssh://aur@aur.archlinux.org/lmon-bin.git`.
- `omarchy-pkg/lmon/` — отдельный рецепт для omarchy-pkgs, не смешивать с AUR.

## Другие каналы

- **openSUSE OBS**: собирает Debian/Ubuntu/Fedora-рецепты; завести проект
  в OBS и подключить `debian/`/`lmon.spec`.
- **NixOS/nixpkgs**: нужен отдельный `buildGoModule`-пакет и `vendorHash`;
  не подготовлен, так как для хеша нужен nix.
- **Alpine**: нужен APKBUILD и MR в aports; можно собрать из того же
  source tarball с `vendor/`.
- **WinGet**: для Windows-пользователей можно добавить манифест
  `martiyanov.lmon`; это отдельный канал, не Linux-репозиторий.
- **Snap/Flatpak**: не лучший первый канал для TUI, которому нужен доступ
  к системным датчикам и ping.

## Что проверять перед отправкой

1. Имя пакета свободно (`lmon`; в Debian/Ubuntu поиск не нашёл пакет).
2. `debian/changelog` актуален, `debian/copyright` соответствует MIT.
3. `go test ./...` и `go build -mod=vendor` проходят на Linux.
4. `preview.png`/описание пакета честно отражают TUI, а не только `.deb`.

## Проверка 22.12.2026

- `packaging/aur/lmon-bin` и `omarchy-pkg/lmon`: успешно собраны `makepkg`
  в Arch-контейнере; `.SRCINFO` сверен с `makepkg --printsrcinfo`.
- Debian: `.deb` собран в `debian:trixie` (`DEB_BUILD_OPTIONS=nocheck`);
  `lintian` ругается только на `initial-upload-closes-no-bugs` (закроется
  номером ITP); man-страница ставится, PIE-бинарь динамически слинкован с libc.
- Ubuntu 24.04: тот же source package собран в `ubuntu:24.04`; lintian —
  только `initial-upload-closes-no-bugs`.

## ITP

- Debian ITP bug: [#1158732](https://bugs.debian.org/1158732) и RFS
  [#1158734](https://bugs.debian.org/1158734): 22.12.2026 закрыты мейнтейнером;
  25.12.2026 переоткрыты после исправления packaging (RFS retitled в
  `RFS: lmon/1.57.4-1 [ITP] -- minimal terminal system monitor`).
- **25.12.2026 16:18** Tobias Frost снова закрыл оба бага: проект слишком новый
  (первый коммит — октябрь 2026), нет доказанной пользовательской базы и
  долгосрочной жизнеспособности; Debian — не PPA для свежих проектов.
  Возвращаться с ITP/RFS — только после роста проекта и появления
  доказательств реального использования.
- Исправления после ревью 25.12.2026: убран `gcc` из Build-Depends,
  `${shlibs:Depends}` вместо жёсткого `libc6`, добавлен
  `Static-Built-Using: ${misc:Static-Built-Using}`, Standards-Version 4.7.4,
  debhelper compat 14, убран deprecated `DH_GOPKG`, добавлен `debian/clean`,
  manpage обновлён до 1.57.4.
- Lintian на `1.57.4-1`: без errors/warnings (только pedantic tags).
- Mentors account: martiyanov@gmail.com; GPG key fingerprint `09F8 F482 1CCE 0BCE 5AB4  47D1 4C8D C406 37B7 3B30`.
- Signed source package `lmon 1.57.4-1` uploaded to mentors.debian.net on
  2026-12-25 (Upload #2): https://mentors.debian.net/package/lmon/
- RFS-запрос: https://bugs.debian.org/1158734 (Bug#1158732 — ITP).
- Salsa account `stef2k` одобрен 25.12.2026; репозиторий и SSH-ключ пока не настроены.
- Ubuntu PPA: https://launchpad.net/~symsym/+archive/ubuntu/lmon
  (`lmon 1.57.2-1ubuntu1`, `noble`; source uploaded, build pending).
  PPA остаётся на 1.57.2: новый source 1.57.3 туда не загружали, пока очередь не разберётся.
