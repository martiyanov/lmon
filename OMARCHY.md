# lmon × Omarchy: где публиковаться и как готовиться к конкурсу

> В запросе было «Omarche»; ниже речь об **Omarchy** — Arch-based Linux-дистрибутиве
> с оболочкой Quickshell. Если имелся в виду другой проект, поправь название.

## Короткий вывод

lmon стоит продвигать **двумя независимыми путями**:

1. **Пакет `lmon` в Omarchy Package Repository** — чтобы `lmon` ставился как
   обычная системная утилита и был доступен всем пользователям Omarchy.
2. **Плагин `io.github.martiyanov.lmon` в Omarchy Plugin Marketplace** — как
   bar-widget/panel для быстрого взгляда и как участие в следующем конкурсе
   плагинов.

Первый путь — это приложение/CLI. Второй — отдельный QML-продукт, который
использует `lmon --once --json`. Не надо пытаться встроить TUI в shell-плагин:
Quickshell-плагин не является терминалом.

В официальные встроенные плагины (`$OMARCHY_PATH/shell/plugins`, пространство
имён `omarchy.*`) идти первым шагом не стоит: это reserved namespace и
first-party каталог. Обычный путь сообщества — marketplace.


### Питч в одну фразу

> lmon — не ещё один CPU-виджет: это полноценный терминальный монитор,
> который можно открыть в баре Omarchy и развернуть в настоящий TUI.

### Что не делать

- не обещать встроить ANSI/TUI внутрь QML-виджета;
- не требовать root и не запускать sudo из плагина;
- не скачивать бинарник из плагина — lmon ставится пакетом;
- не пытаться сразу попасть в `omarchy.*` как first-party;
- не ждать объявления конкурса, чтобы начать подготовку.

## Куда именно можно попасть

| Место | Что это | lmon |
|---|---|---|
| `omarchy-pkgs` / `pkgs.omarchy.org` | официальный пакетный репозиторий Omarchy | **главная цель для приложения**: пакет `lmon` |
| AUR | Arch User Repository, не проверяется Omarchy | запасной `lmon-bin`, если официальный пакет не примут |
| `plugins.omarchy.org` | маркетплейс shell-плагинов сообщества | **главная цель для конкурса**: QML-плагин к lmon |
| `omarchy/shell/plugins` | встроенные first-party-плагины, namespace `omarchy.*` | не первый шаг; only by PR/приглашение |
| `awesome-omarchy`, `omarchyarchive.com` | каталоги/подборки, не установка | бонус после публикации |

## Факты из документации

### 1. Пакетный репозиторий

- [Omarchy Package Repository](https://github.com/omacom/omarchy-pkgs) —
  `pkgs.omarchy.org`, каналы `edge → rc → stable`, архитектуры
  `x86_64` и `aarch64`.
- Пакет — это `pkgbuilds/<package>/PKGBUILD` + `.omarchy/package.json`.
  В PR нужны pinned sources, checksums, upstream watch; сборка идёт через
  Docker/Podman/Arch CI.
- Для нового пакета есть `bin/add-package --local --scaffold`, затем
  `bin/release-owners` (или PR, где CI подскажет строки).
- `docs/upstream-sources.md`: для публичного GitHub-релиза подходит
  `"watch": {"github":"martiyanov/lmon","pattern":"v(?P<version>...)"}`.
  Обновления потом приходят автоматически через upstream watch.
- Пользователь ставит пакет через меню **Install → Package** (или
  `pacman -S lmon`).
- [Arch AUR](https://aur.archlinux.org/) — резервный вариант, но AUR не
  проверяется командой Arch и не даёт официального канала Omarchy.
- Проверка на 22.12.2026: `lmon` не найден ни в `omarchy-pkgs`, ни в AUR.
  Имя свободно; перед PR всё равно проверить `bin/add-package` и `package.json`.

### 2. Плагин Marketplace

- [Omarchy Plugin Marketplace](https://plugins.omarchy.org/) —
  каталог shell-плагинов и форма подачи.
- [Shell Plugins manual](https://omarchy.org/manual/shell-plugins/) —
  плагины живут внутри одного долгого процесса Quickshell; они **не в песочнице**,
  работают с правами пользователя.
- У плагина в корне публичного GitHub-репозитория должны быть:
  `manifest.json`, README с установкой/удалением, лицензия, root preview
  (`preview.png|jpg|webp|avif|gif`), уникальный ID вне `omarchy.*`.
  ID рекомендуется вида `io.github.<author>.<name>`.
- [`SUBMISSION.md`](https://github.com/omacom/omarchy-plugin-marketplace/blob/main/SUBMISSION.md):
  категория `System`, теги из разрешённого списка (например `system`, `bar`),
  проверка совместимости с Omarchy Quattro, затем marketplace listing.
- Вид плагина: `bar-widget`, `panel`, `overlay`, `menu`, `service`; один
  manifest может объявлять несколько. Для lmon логичны
  `bar-widget` + `panel` (+ возможно `service`).
- Плагин должен быть совместим с Omarchy 4.5/4.6+; сторонние плагины получают
  capability-scoped фасады, а не всё дерево host-объектов.
- Marketplace проверяет структуру и совместимость, но **не является
  security-аудитом**; плагин исполняется без sandbox. Это важно для lmon:
  только `lmon --once --json`, без паролей, sudo и сложных shell-конвейеров.

### 3. Конкурсы

- [contest.omarchy.org](https://contest.omarchy.org/) показывает только
  Plugin Contest #1 (закрыт 28.08.2026) и #2 (голосование закрыто 27.11.2026,
  итоги объявлены 04.12.2026).
- Второй конкурс: 100 плагинов, 575 голосов, призовой фонд $10 000; первое
  место — Station ($3 000).
- Официальный [пост с итогами](https://omarchy.org/news/2026/12/the-second-plugin-competition-winners/)
  говорит «More competitions are coming. Stay tuned», но **дата третьего
  конкурса не объявлена** (по состоянию на 22.12.2026).
- Поэтому подготовка = получить рабочий marketplace listing и держать его
  обновлённым до анонса. Условия следующего конкурса проверять на contest.omarchy.org,
  а не предполагать, что они совпадают с прошлыми.

## Почему lmon может выделиться

В маркетплейсе уже есть простые системные виджеты (например, System Monitor
и pulseView). lmon отличается не «ещё одним CPU%», а тем, что это настоящий
терминальный монитор:

- цветовые пороги и гибридная таблица;
- сеть + gateway + CPU + память + температура + диск;
- `--matrix`, `--rain`, `--horizontal`, `--compact` — визуальные режимы;
- `--json`, `--exit-code`, `--profile`, `--top N`, конфиг;
- один статический бинарник, без Python/Node/сервера.

Плагин должен продавать именно **полноценную диагностику**, а не дублировать
простой bar-widget.

## Предлагаемый плагин

**ID:** `io.github.martiyanov.lmon` (проверить уникальность в marketplace).
**Название:** `lmon — system pulse`.
**Категория:** System. **Теги:** system, bar, quickshell.

### Что делает

- **Bar widget:** один компактный индикатор «худшего» состояния и, по
  настройке, 2–3 ключевых значения (`NET`, `CPU`, `MEM`); цвет — как в lmon.
- **Panel по клику:** таблица из `lmon --once --json` с полными именами,
  значениями и состояниями; настройка `cols`, `profile`, интервала опроса.
- **Кнопка «Open lmon»:** запустить полноценный TUI lmon в терминале
  Omarchy (включая `--matrix --rain`, `--horizontal`).
- **Ошибка/нет датчика:** честный значок; не выдумывать значения.
- **Без root** по умолчанию. `--gpu`, `--fans`, `--system` и т.п. — только
  если пользователь сам включит и они доступны.

### Как получать данные

- Запускать `lmon --once --json --no-hints` (одна JSON-строка; стабильный
  контракт `time`, `exit_code`, `columns[].{id,head,value,state}`).
- Опрос через `Process`/таймер Quickshell, интервал 2–5 с; кэшировать
  последний успешный JSON; не запускать второй Quickshell.
- Не парсить цветной ANSI-вывод и не встраивать TUI.
- Если `lmon` не установлен — показать понятную подсказку об установке
  пакета, не скачивать и не запускать бинарник из плагина.
- Не хранить секреты и не выполнять пользовательские команды без явного
  согласия.

### Актуальный manifest

```json
{
  "schemaVersion": 1,
  "id": "io.github.martiyanov.lmon",
  "name": "lmon — system pulse",
  "version": "1.2.0",
  "author": "martiyanov",
  "description": "Minimal terminal-grade system diagnostics in the Omarchy bar.",
  "kinds": [
    "bar-widget"
  ],
  "entryPoints": {
    "barWidget": "BarWidget.qml"
  },
  "barWidget": {
    "displayName": "lmon",
    "description": "System pulse from lmon",
    "category": "System",
    "allowMultiple": false,
    "defaultSection": "right",
    "defaults": {
      "items": "CM",
      "style": "blocks",
      "cols": "NGLMTC",
      "interval": 5
    },
    "schema": [
      {
        "key": "items",
        "type": "string",
        "label": "Bar items",
        "description": "lmon column letters, e.g. CM or CLM",
        "defaultValue": "CM"
      },
      {
        "key": "style",
        "type": "string",
        "label": "Bar style",
        "description": "blocks (graphical, default) or text",
        "defaultValue": "blocks"
      },
      {
        "key": "cols",
        "type": "string",
        "label": "Panel columns",
        "description": "lmon columns shown in the popup",
        "defaultValue": "NGLMTC"
      },
      {
        "key": "interval",
        "type": "integer",
        "label": "Poll interval (seconds)",
        "min": 1,
        "max": 60,
        "step": 1,
        "defaultValue": 5
      }
    ]
  }
}
```

Точные поля manifest и API QML проверены на Omarchy 4.6 (Try Omarchy): bar-widget,
встроенный KeyboardPanel, настройки через `omarchy bar set` / `shell.json`.

## План пакета `lmon` для omarchy-pkgs

- Имя `lmon` (не `lmon-bin`, если пакет собирается из релизных архивов;
  проверить политику имён).
- `arch=('x86_64' 'aarch64')`, `pkgrel=1`.
- `source` — release-архивы `lmon_linux_amd64.tar.gz`/`lmon_linux_arm64.tar.gz`
  с pinned версией и sha256; `package()` — `install -Dm755`.
- `depends=('glibc')` (проверить на Arch; Go-бинарь статический).
- `.omarchy/package.json`: `source: local`,
  upstream watch GitHub `martiyanov/lmon` с pattern `v(?P<version>...)`.
- PR в `omarchy-pkgs` через `bin/add-package`; локальная/CI-сборка; после
  принятия — канал stable/edge по политике репозитория.
- AUR `lmon-bin` — только как fallback; не дублировать, если официальный
  пакет уже принят.

## Подготовка к следующему конкурсу

1. **P0:** собрать и выложить пакет `lmon` в omarchy-pkgs; проверить установку
   на Omarchy-ВМ через меню **Install → Package** (и `lmon --version`).
2. **P0:** сделать отдельный публичный GitHub-репозиторий плагина; в корне:
   manifest, README с install/remove, MIT, preview (лучше GIF 5–8 с: bar →
   panel → TUI), скриншоты всех режимов.
3. **P0:** пройти marketplace submission/validation; получить listing до
   открытия конкурса; проверить ID.
4. **P1:** bar-widget + встроенный KeyboardPanel + кнопка открытия TUI; настройки items/style/cols/interval; CPU/MEM по умолчанию; graceful error states; no sudo; тест на Omarchy 4.6.
5. **P1:** README/лендинг с одной фразой «lmon — не ещё один CPU-виджет,
   а полноценный терминальный монитор в баре»; короткое демо.
6. **P2:** когда contest.omarchy.org анонсирует следующий конкурс — подать
   существующий listing; не ждать анонса, чтобы не потерять время.

## Риски и ограничения

- Плагин — QML внутри Quickshell, а не TUI: не обещать встраивание терминала.
- Плагины не в песочнице; marketplace не гарантирует безопасность — минимум
  привилегий, только чтение JSON, без секретов.
- `lmon --once --json` должен оставаться стабильным контрактом; версия JSON
  должна быть в README/плагине.
- Omarchy 4.5/4.6 — API может меняться; нужен тест на текущей ВМ и
  `omarchy-shell shell rescanPlugins`.
- AUR не равен official-репозиторию; не смешивать.
- Конкурс #3 ещё не анонсирован; не заявлять дату и не обещать приз.

## Источники

- [Omarchy Shell Plugins manual](https://omarchy.org/manual/shell-plugins/)
- [omarchy-shell reference](https://github.com/omacom/omarchy/blob/quattro/docs/omarchy-shell.md)
- [Plugin Marketplace repo](https://github.com/omacom/omarchy-plugin-marketplace)
- [Plugin submission guide](https://github.com/omacom/omarchy-plugin-marketplace/blob/main/SUBMISSION.md)
- [Develop a Plugin](https://plugins.omarchy.org/develop.html)
- [Omarchy Package Repository](https://github.com/omacom/omarchy-pkgs)
- [Package contributor guide](https://github.com/omacom/omarchy-pkgs#contribute-a-package)
- [Upstream watches](https://github.com/omacom/omarchy-pkgs/blob/master/docs/upstream-sources.md)
- [Contest site](https://contest.omarchy.org/)
- [Second contest winners](https://omarchy.org/news/2026/12/the-second-plugin-competition-winners/)

## Статус публикации

- Плагин: [martiyanov/omarchy-lmon](https://github.com/martiyanov/omarchy-lmon),
  заявка [marketplace#19306](https://github.com/omacom/omarchy-plugin-marketplace/issues/19306)
  — **listed** (manual-setup), [запись](https://omarchyplugins.com/plugin.html?id=io.github.martiyanov.lmon);
  verified snapshot `8fa428e` (v1.2.0), issue closed 23.12.2026.
- Пакет: PR [omarchy-pkgs#6359](https://github.com/omacom/omarchy-pkgs/pull/6359).
- tmux: [martiyanov/lmon-tmux](https://github.com/martiyanov/lmon-tmux),
  PR в список [tmux-plugins/list#144](https://github.com/tmux-plugins/list/pull/144).
- Анонс: [lmon discussions#2](https://github.com/martiyanov/lmon/discussions/2).
- Оба Arch-рецепта собраны в контейнере; Debian-пакет собран в `debian:trixie`.
