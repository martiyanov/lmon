// Command lmon is a minimal terminal monitor: a fixed header row followed by
// a stream of measurements — ping to the internet, ping to the gateway,
// load average, memory and CPU temperature — colored green/yellow/red.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"net/netip"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/martiyanov/lmon/internal/meter"
	"github.com/martiyanov/lmon/internal/netping"
)

const version = "1.57.3"

const helpTextRu = `lmon ` + version + ` — минимальный монитор сети и нагрузки.

Заголовок закреплён внизу окна, значения стекаются над ним.
Подписи колонок залиты цветом текущего состояния — статус читается
по «ленте» внизу даже в окне высотой 2 строки. При изменении размера
терминала число строк подстраивается, заголовок остаётся на месте.

Колонки (в скобках — буква для --cols):
  NET (N)  — пинг до внешнего хоста (--target / LMON_TARGET, по умолчанию
             8.8.8.8), мс. Поддерживается IPv6-литерал, в том числе
             link-local с зоной: fe80::1%en0. Качество канала до интернета.
  GTW (G)  — пинг до шлюза (--gw / LMON_GW; по умолчанию определяется
             автоматически: route/netstat/ipconfig на macOS, ip route и
             /proc/net/route на Linux, route print на Windows).
             Не определился — «·».
  RUN (L)  — сколько программ в среднем ждёт процессора (классический
             load average, целая часть). На Windows показателя нет («·»).
  MEM (M)  — занятая память, %.
  TMP (T)  — температура CPU, °C. На macOS нужен smctemp (без него «·»);
             на Linux читается из sysfs; на Windows нет датчика («·»).
  CPU (C)  — загрузка CPU, % (--cpu).
  IOW (I)  — iowait CPU, % (--iowait; только Linux, иначе «·»).
  I/O (K)  — занятость диска, % (--disk-busy; Windows — PDH, macOS — IOKit, без админа).
  FAN (F)  — скорость вентиляторов, % (--fans; Linux: PWM hwmon + вентилятор GPU).
             --fans-all — по колонке на каждый вентилятор (F1, F2… + GF для GPU),
             --fans-list — список с индексами и оборотами.
  GPW (W)  — потребление GPU, Вт (--gpu-power; Linux/NVIDIA).
  NVM (V)  — температура NVMe, °C (--nvme; Linux).
  LAT (A)  — средняя латентность диска, мс (--disk-io; Linux).
  QUE (Q)  — очередь запросов к диску (--disk-io; Linux).
  RX (R)   — приём по сети (--net-rate; Linux/macOS): <1000 — КБ/с,
             M — МБ/с, G — ГБ/с.
  TX (J)   — передача по сети, те же единицы.
  ERR (E)  — ошибки/дропы сети в секунду (--net-rate; Linux/macOS).
  DR/DI    — диск (--disk-rate; macOS): DR — МБ/с, крупнее в G/T;
             DI — IOPS, крупнее в K/G.
  MPS (MP) — давление памяти: 0 normal, 1 warning, 2 critical (--pressure; macOS).
  PSI (Z)  — давление на память, avg10 % (--psi; Linux).
  SVC (O)  — упавшие systemd-юниты (--system; Linux).
  UPD (X)  — нужна перезагрузка: 0/1 (--system; Linux).
  PWR (PW) — потребление пакета CPU, Вт (--cpu-power; Linux, нужен root).
  WEA (WR) — износ NVMe, % (--nvme-smart; Linux, нужен root/smartctl).
  SWP (S)  — занятые swap/файл подкачки, % (--swap; Windows читает
             pagefile через PDH, без прав администратора).
  DSK (U)  — занято на системном диске, % (--disk).
  BAT (B)  — заряд батареи, % (--batt; шкала перевёрнута: меньше — хуже).
  GPU (P)  — загрузка GPU, % (--gpu; macOS — ioreg без sudo,
             Linux — nvidia-smi или sysfs, Windows — «·»).
   G° (H)  — температура GPU, °C (--gputemp; Linux — nvidia-smi/hwmon,
             macOS/Windows — «·», датчика без прав администратора нет).

Режимы отображения:
  --bars        — вместо цифр цветные квадраты ███, градация цвета
                  (старое имя --blocks тоже работает)
                  от зелёного через жёлтый к красному по шкале каждой
                  колонки. Статус видно боковым зрением. Тусклый
                  квадрат — датчика нет.
  --hybrid      — устарел: гибрид теперь по умолчанию
  --plain       — цифры без цветной подложки (выключить гибрид)
  --compact     — по одной букве и одному цветному блоку на параметр,
                  без пробелов (фиолетовый — нет датчика, красный — нет ответа).
  --horizontal  — горизонтальная цветная лента: параметр = строка,
                  время идёт вправо; --labels full|short — подписи.
  --rain        — направление: заголовок сверху, новые значения
                  появляются под ним и падают вниз; символы/цвета как обычно.
  --rain --matrix — падающие значения в формате matrix. При старте набор
                  символов выбирается случайно из безопасных; нулевой
                  уровень — ·/./,/… по центру, иначе три разных символа.
  --matrix      — матричный стиль: зелёный, катакана/цифры/латиница;
                  ноль — ·/./,/… иначе три разных символа.

Набор колонок:
  --cols NG,CSB  — свой набор и порядок (каждая буква — колонка,
                   разделители запятая/пробел/плюс, регистр не важен;
                   LMON_COLS). Две запятые подряд — пустой столбик: NG,,M.
                   Флаги --cpu и др. добавляют колонки справа.

  Буквы колонок (все двенадцать):
    N — сеть      G — шлюз       L — очередь CPU  M — память
    T — t°C CPU   C — загрузка CPU (%)
    I — iowait    S — swap       U — диск (можно D)  B — батарея
    K — занятость диска (--disk-busy, Windows/macOS)
    F — скорость вентиляторов, % (--fans, Linux)
    W/Y/A/Q/R/J/E/Z/O/X — GPU power, NVMe, диск, сеть, PSI, systemd
    PW/WR — CPU power и износ NVMe (нужен root)
    P — загрузка GPU (%)         H — t°GPU

  По умолчанию: NET GTW CPU RUN MEM C° DSK SWP — сеть, процессор,
  память, температура и диск. Остальное добавляется флагами.

  Примеры: только сеть и память — lmon --cols NM
           swap перед памятью  — lmon --cols N,SG,M
           пустой столбик      — lmon --cols NG,,M
  --once         — одна строка значений без заголовка; цвет только на
                   терминале, в пайпе — чистый текст (tmux/скрипты):
                   set -g status-right '#(lmon --once --cols=NGMC)'

Цвета: зелёный — норма, жёлтый — внимание, красный — плохо.
Пороги (зелёный ≤ / жёлтый ≤ / дальше красный):
  NET: 50/150 мс   GTW: 10/50 мс   RUN: по ядрам* MEM: 60/85
  TMP: 60/75       CPU: 50/80      IOW: 5/20    SWP: 30/70
  DSK: 80/90       I/O: 60/85   BAT: наоборот — ≥50 зелёный, ≥20 жёлтый, ниже красный
Значения крупнее 999 показываются как +++.
* RUN: зелёный — пока очередь не длиннее числа ядер,
  жёлтый — до двух ядер очереди, дальше красный.

Диагностика: что значат плохие цифры
  • NET и GTW красные вместе — проблема локальная: Wi-Fi, роутер, кабель.
    Только NET красный — внешний маршрут или провайдер.
  • AVG высокий, а CPU низкий — система не считает, а ждёт: диск, сеть,
    локи. Высокий IOW подтверждает: ждём диск (Linux).
  • MEM красный и SWP растёт — память кончилась, ушло в своп, всё станет
    медленным. Закрыть пожирателей памяти или добавить RAM.
  • CPU ≈ 100 долго — какой-то процесс съел процессор; виновника
    покажет top.
  • TMP > 80–90 — перегрев/троттлинг: забились вентиляторы, пыль
    или длительная пиковая нагрузка.
  • DSK > 90 — кончается место на диске; система начинает сбоить.

Использование:
  lmon               — бесконечно, примерно раз в секунду
  lmon 20            — 20 строк и выход
  lmon --interval 5  — период обновления 5 секунд (по умолчанию 1)
  lmon --bars        — режим цветных квадратов
  lmon --plain       — цифры без цветной подложки
  lmon --compact     — минимализм: одна буква и один цветной блок на параметр
  lmon --horizontal  — строки-параметры, цветная история вправо
  lmon --three-columns — явный режим 3 колонок
  lmon --rain          — цифры падают вниз
  lmon --rain --bars   — блоки падают вниз
  lmon --rain --matrix — падающие символы по визуальному весу
  lmon --matrix        — катакана/цифры/латиница в стиле фильма
  lmon --mono --bars   — ч/б заполнение без цвета
  lmon --compact --matrix — по одному символу заполнения
  lmon --horizontal --labels full   # полные подписи
  lmon --once --json — машиночитаемая строка для скриптов
  lmon --once --exit-code — 0/1/2 по порогам для cron
  lmon --profile server   — пресет для сервера
  lmon --top 10       — топ-10 процессов по CPU
  lmon --cpu --swap  — вернуть CPU/swap, если их убрали из --cols
  lmon --gpu         — добавить колонку загрузки GPU
  lmon --gpu-list    — список видеокарт (индекс: имя)
  lmon --gpu-index 1 — какую карту показывать (по умолчанию 0)
  lmon --gpu-index 0,1 --gpu --gputemp
                     — по колонке на каждую GPU: G0/G1 и T0/T1
  lmon --disk-busy   — занятость диска, % (Windows/macOS)
  lmon --fans        — скорость вентиляторов, % (Linux: hwmon + GPU)
  lmon --fans-list   — список вентиляторов: индекс, RPM, %
  lmon --fans-all    — колонка на каждый вентилятор
  lmon --all         — все доступные колонки сразу
  lmon --gpu-power --nvme --disk-io --net-rate --psi --system
                     — расширенные индикаторы (Linux)
  lmon --cols TNGC   — свой набор и порядок колонок
  lmon --ping VPN=… --cols NG,VPN,M
                     — пинг-колонку тоже можно поставить в нужное место
  lmon --thresholds NET=100/200/500
                     — свои пороги цвета (например, для мобильного
                       интернета); колонка=зелёный/жёлтый/красный
  lmon --ping VPN=10.8.0.1
                     — своя колонка пинга до любого хоста (имя 2–3
                       символа); VPN не подключён — в TUI «...»,
                       в --once — 999.
                       Место в выводе — в --cols (NG,VPN,M).
                       Повторяемо: несколько --ping; LMON_PING
  lmon --once        — одна строка значений; цвет только на терминале
  lmon --no-hints    — без подсказок о недоступных колонках
  lmon help          — эта справка
  lmon --version     — версия

Настройки (флаги и переменные окружения):
  --target    LMON_TARGET     внешний хост: IPv4, DNS-имя или IPv6-литерал
  --gw        LMON_GW         шлюз (по умолчанию — автоопределение;
                              семейство адресов — как у --target)
  --interval    LMON_INTERVAL     период обновления, сек (0 < x ≤ 3600).
                              При таймаутах пинга строка идёт реже:
                              строка = измерение + интервал; бюджет пинга
                              ограничен двумя интервалами
  --thresholds  LMON_THRESHOLDS   свои пороги цвета: КОЛОНКА=з/ж/к через
                              запятую, числа через / — NET=100/200/500,
                              RUN=8/16/32; LMON_THRESHOLDS
  --disk-busy   LMON_DISK_BUSY  занятость диска, % (Windows PDH / macOS IOKit; колонка I/O)
  --symbols     LMON_SYMBOLS    в --once: «...» вместо 999 для «нет ответа»
  --json        LMON_JSON       JSON для --once и --top (машиночитаемый вывод)
  --exit-code   LMON_EXIT_CODE  с --once: код 1 при warning, 2 при critical
  --profile     LMON_PROFILE    пресет колонок: server, desktop или network
  --top N       LMON_TOP        топ-N процессов по CPU и выход (Unix)
  --plain       LMON_PLAIN      цифры без цветной подложки (гибрид выключен)
  --compact     LMON_COMPACT    одна буква и один цветной блок на параметр, без пробелов
  --horizontal  LMON_HORIZONTAL горизонтальная цветная лента (TUI)
  --resize-window LMON_RESIZE_WINDOW адаптивная таблица (по умолчанию)
  --three-columns LMON_THREE_COLUMNS явный режим 3 колонок
  --labels      LMON_LABELS     подписи в горизонтальном режиме: full или short
  --rain        LMON_RAIN       направление вниз: новые значения сверху
  --matrix      LMON_MATRIX     матричный стиль (любой режим)
  --mono        LMON_MONO       ч/б заполнение: · ░ ▒ ▓ █ (авто при NO_COLOR)
  --gpu-index   LMON_GPU_INDEX  индекс или список GPU для --gpu/--gputemp: 0 или 0,1
  --gpu-list    LMON_GPU_LIST   показать список GPU и выйти
  --all         LMON_ALL        все доступные колонки (с --ping — ещё и они)
  --fans        LMON_FANS       скорость вентиляторов, % (Linux: hwmon PWM + GPU)
  --fans-all    LMON_FANS_ALL   по колонке на каждый вентилятор (Linux)
  --fans-list   LMON_FANS_LIST  список вентиляторов и выйти
  --gpu-power   LMON_GPU_POWER  потребление GPU, Вт (Linux/NVIDIA)
  --nvme        LMON_NVME       температура NVMe, °C (Linux)
  --disk-io     LMON_DISK_IO    латентность и очередь диска (Linux)
  --net-rate    LMON_NET_RATE   RX/TX КБ/с и ошибки сети (Linux/macOS)
  --disk-rate   LMON_DISK_RATE  скорость диска, МБ/с и IOPS (macOS)
  --pressure    LMON_PRESSURE   давление памяти 0/1/2 (macOS)
  --psi         LMON_PSI        давление на память (Linux)
  --system      LMON_SYSTEM     упавшие юниты и reboot-required (Linux)
  --cpu-power   LMON_CPU_POWER  потребление CPU, Вт (Linux, нужен root)
  --nvme-smart  LMON_NVME_SMART износ NVMe, % (Linux, нужен root)
  --config PATH LMON_CONFIG   файл настроек (по умолчанию
                              XDG_CONFIG_HOME/lmon/config или
                              ~/.config/lmon/config; Windows: AppData)
  --save-config                сохранить текущие настройки в файл и выйти
  --no-config                  не читать файл настроек
  --temp-cmd    LMON_TEMP_CMD  внешняя команда, печатающая температуру CPU
                              в °C (берётся первое число). Нужна на Windows,
                              где нет штатного API: например, LHM через
                              PowerShell.

Примеры:
  lmon --target 1.1.1.1
  lmon --bars --cpu --batt 30
  LMON_COLS=NGMC lmon --once

Колонки, которых в системе нет, скрываются автоматически (например,
RUN и C° в Windows, iowait в macOS): вместо датчика не показывается «·».
При старте lmon печатает, что скрыто и чем заменить (--cpu и т. п.).
«·» остаётся только для датчиков, которые бывают, но сейчас недоступны
(TMP без smctemp, GPU без nvidia-smi). «...» в TUI (или 999 в --once;
с --symbols — тоже «...») — ICMP-ответ не пришёл:
хост, файрвол или сеть. Подсказки не блокируют запуск; отключить:
--no-hints или LMON_NO_HINTS=1.

Первая строка после запуска может быть завышена: Wi-Fi-радио
просыпается. Дальше значения стабилизируются.

Пинг выполняется системной утилитой ping (нет утилиты — «·»).
Интервал отсчитывается от начала цикла, поэтому долгие измерения
не накапливают задержку.

Язык сообщений: lmon --lang ru|en — иначе автоматически по локали
(LANG/LC_ALL). Эта справка: lmon --lang ru help.
`

const helpTextEn = `lmon ` + version + ` — a minimal network and system load monitor.

The header ribbon is pinned to the bottom of the window; values stream
above it. Header cells carry the color of the current state, so the
status is readable at a glance even in a 2-line window. On resize the
number of lines adapts; the header stays in place.

Columns (letter in parentheses is for --cols):
  NET (N)  — ping to an external host (--target / LMON_TARGET, default
             8.8.8.8), ms. IPv6 literals supported, including link-local
             with a zone: fe80::1%en0. Overall internet link quality.
  GTW (G)  — ping to the gateway (--gw / LMON_GW; auto-detected by
             default: route/netstat/ipconfig on macOS, ip route and
             /proc/net/route on Linux, route print on Windows).
             Not detected — «·».
  RUN (L)  — average number of programs waiting for the CPU (the classic
             load average, integer part). Not available on Windows («·»).
  MEM (M)  — memory in use, %.
  TMP (T)  — CPU temperature, °C. On macOS requires smctemp (otherwise «·»);
             on Linux read from sysfs; on Windows there is no sensor («·»).
  CPU (C)  — CPU usage, % (--cpu).
  IOW (I)  — CPU iowait, % (--iowait; Linux only, otherwise «·»).
  I/O (K)  — disk busy time, % (--disk-busy; Windows uses PDH, macOS IOKit; no admin).
  FAN (F)  — fan speed, % (--fans; Linux: hwmon PWM + GPU fan).
             --fans-all — one column per fan (F1, F2… + GF for GPU),
             --fans-list — list indexes and RPM.
  GPW (W)  — GPU power, W (--gpu-power; Linux/NVIDIA).
  NVM (V)  — NVMe temperature, °C (--nvme; Linux).
  LAT (A)  — average disk latency, ms (--disk-io; Linux).
  QUE (Q)  — disk I/O queue (--disk-io; Linux).
  RX (R)   — network receive (--net-rate; Linux/macOS): <1000 KB/s,
             M = MB/s, G = GB/s.
  TX (J)   — network transmit, same units.
  ERR (E)  — network errors/drops per second (--net-rate; Linux/macOS).
  DR/DI    — disk (--disk-rate; macOS): DR MB/s, larger in G/T;
             DI IOPS, larger in K/G.
  MPS (MP) — memory pressure: 0 normal, 1 warning, 2 critical (--pressure; macOS).
  PSI (Z)  — memory pressure, avg10 % (--psi; Linux).
  SVC (O)  — failed systemd units (--system; Linux).
  UPD (X)  — reboot required: 0/1 (--system; Linux).
  PWR (PW) — CPU package power, W (--cpu-power; Linux, root required).
  WEA (WR) — NVMe wear, % (--nvme-smart; Linux, root required).
  SWP (S)  — swap/pagefile in use, % (--swap; on Windows it reads
             pagefile via PDH, no admin rights).
  DSK (U)  — root disk usage, % (--disk).
  BAT (B)  — battery charge, % (--batt; inverted scale: less is worse).
  GPU (P)  — GPU utilization, % (--gpu; on macOS via ioreg without sudo,
             on Linux via nvidia-smi or sysfs, on Windows — «·»).
   G° (H)  — GPU temperature, °C (--gputemp; on Linux via nvidia-smi/hwmon,
             macOS/Windows — «·», no sensor without admin rights).

Display modes:
  --bars        — colored blocks ███ instead of digits; green → yellow → red
                  along each column's scale. A purple block means no sensor,
                  a red block means no reply. --blocks is a legacy alias.
  --hybrid      — deprecated: hybrid is now the default
  --plain       — digits without the state-colored background
  --compact     — one letter and one colored block per parameter, no gaps
                  (purple = no sensor, red = no reply).
  --horizontal  — horizontal color timeline: one row per parameter,
                  time flows right; --labels full|short selects labels.
  --rain        — direction: header stays on top, new values appear
                  under it and fall down; symbols/colors unchanged.
  --rain --matrix — falling matrix values: halfwidth katakana, digits and
                  Latin letters; level zero is ·/./ centered, otherwise
                  three different glyphs.
  --matrix      — matrix style: green katakana/digits/Latin; zero is
                  ·/./,/… otherwise three different glyphs.

Column set:
  --cols NG,CSB  — your own set and order (each letter is a column;
                   separators comma/space/plus, case-insensitive;
                   LMON_COLS). Two commas in a row add an empty column: NG,,M.
                   Flags like --cpu add columns on the right.

  Column letters (all twelve):
    N — network   G — gateway    L — CPU queue  M — memory
    T — CPU °C    C — CPU usage (%)
    I — iowait    S — swap       U — disk (D works too)  B — battery
    K — disk busy (--disk-busy, Windows/macOS)
    F — fan speed, % (--fans, Linux)
    W/Y/A/Q/R/J/E/Z/O/X — GPU power, NVMe, disk, network, PSI, systemd
    PW/WR — CPU power and NVMe wear (root required)
    P — GPU usage (%)            H — GPU °C

  Default: NET GTW CPU RUN MEM C° DSK SWP — network, CPU, memory,
  temperature and disk. Everything else is opt-in.

  Examples: network and memory only — lmon --cols NM
            swap before memory    — lmon --cols N,SG,M
            empty spacer          — lmon --cols NG,,M

Colors: green — normal, yellow — attention, red — bad;
purple — no sensor (block/compact), bright red block — no reply.
TUI: header shows the current sample, the row above is one sample older.
Thresholds (green ≤ / yellow ≤ / then red):
  NET: 50/150 ms   GTW: 10/50 ms   RUN: per cores* MEM: 60/85
  TMP: 60/75       CPU: 50/80      IOW: 5/20    SWP: 30/70
  DSK: 80/90       I/O: 60/85   BAT: inverted — ≥50 green, ≥20 yellow, below red
Values above 999 are shown as +++.
* RUN: green while the queue fits within the core count,
  yellow up to twice the cores, red above that.

Diagnostics: what bad numbers mean
  • NET and GTW both red — the problem is local: Wi-Fi, router, cable.
    Only NET red — the route or the ISP.
  • RUN high while CPU is low — the system is waiting, not computing:
    disk, network, locks. High IOW confirms: waiting on the disk (Linux).
  • MEM red and SWP growing — memory is exhausted, everything went to
    swap and will get slow. Close memory hogs or add RAM.
  • CPU ≈ 100 for a long time — a process is eating the CPU; top will
    name the culprit.
  • TMP > 80–90 — overheating/throttling: clogged fans, dust,
    or a sustained peak load.
  • DSK > 90 — the disk is running out of space; things start to break.

Usage:
  lmon               — forever, about once per second
  lmon 20            — 20 lines, then exit
  lmon --interval 5  — refresh period of 5 seconds (default 1)
  lmon --bars        — colored blocks mode
  lmon --plain       — digits without the state-colored background
  lmon --compact     — minimal: one letter and one colored block per parameter
  lmon --horizontal  — parameter rows, color history to the right
  lmon --three-columns — explicit 3-column layout
  lmon --rain          — digits falling down
  lmon --rain --bars   — blocks falling down
  lmon --rain --matrix — falling weight-ordered glyphs
  lmon --matrix        — normal mode without digits, fill only
  lmon --mono --bars   — monochrome fill, no color
  lmon --compact --matrix — one glyph per parameter
  lmon --horizontal --labels full   # full labels
  lmon --cpu --swap  — restore CPU/swap if removed from --cols
  lmon --gpu         — add the GPU utilization column
  lmon --gpu-list    — list GPUs (index: name)
  lmon --gpu-index 1 — which GPU to show (default 0)
  lmon --gpu-index 0,1 --gpu --gputemp
                     — one column per GPU: G0/G1 and T0/T1
  lmon --disk-busy   — disk busy time %, Windows/macOS
  lmon --fans        — fan speed, % (Linux: hwmon + GPU)
  lmon --fans-list   — list fans: index, RPM, %
  lmon --fans-all    — one column per fan
  lmon --all         — every available column at once
  lmon --gpu-power --nvme --disk-io --net-rate --psi --system
                     — extended indicators (Linux)
  lmon --cols TNGC   — your own set and order of columns
  lmon --ping VPN=… --cols NG,VPN,M
                     — ping columns can be placed in the order too
  lmon --thresholds NET=100/200/500
                     — your own color thresholds (e.g. for mobile
                       internet); column=green/yellow/red
  lmon --ping VPN=10.8.0.1
                     — your own ping column to any host (2-3 char
                       name); VPN down — «...» in TUI, 999 in --once.
                       Position it with --cols (NG,VPN,M).
                       Repeatable; LMON_PING
  lmon --once --json — machine-readable one-line output
  lmon --once --exit-code — 0/1/2 thresholds for cron
  lmon --profile server   — server column preset
  lmon --top 10       — top-10 processes by CPU
  lmon --once        — one line; colored only on a terminal
  lmon --no-hints    — start without hints about unavailable columns
  lmon help          — this help
  lmon --version     — version

Settings (flags and environment variables):
  --target    LMON_TARGET     external host: IPv4, DNS name or IPv6 literal
  --gw        LMON_GW         gateway (auto-detected by default; the address
                              family must match --target)
  --interval    LMON_INTERVAL   refresh period, seconds (0 < x ≤ 3600).
                              On ping timeouts rows come slower:
                              a row = measurement + interval; the ping
                              budget is capped at two intervals
  --thresholds  LMON_THRESHOLDS   your own color thresholds:
                              COL=g/y/r, comma-separated groups, numbers
                              slashed — NET=100/200/500, RUN=8/16/32;
                              LMON_THRESHOLDS
  --disk-busy   LMON_DISK_BUSY  disk busy time %, Windows PDH / macOS IOKit (column I/O)
  --symbols     LMON_SYMBOLS    in --once: «...» instead of 999 for “no reply”
  --json        LMON_JSON       JSON for --once and --top (machine-readable)
  --exit-code   LMON_EXIT_CODE  with --once: exit 1 on warning, 2 on critical
  --profile     LMON_PROFILE    column preset: server, desktop or network
  --top N       LMON_TOP        top-N processes by CPU and exit (Unix)
  --plain       LMON_PLAIN      digits without the state-colored background
  --compact     LMON_COMPACT    one letter and one colored block per parameter, no gaps
  --horizontal  LMON_HORIZONTAL horizontal color timeline (TUI)
  --resize-window LMON_RESIZE_WINDOW responsive table (default on)
  --three-columns LMON_THREE_COLUMNS explicit 3-column layout
  --labels      LMON_LABELS     horizontal mode labels: full or short
  --rain        LMON_RAIN       down direction: new values on top
  --matrix      LMON_MATRIX     matrix style (any mode)
  --mono        LMON_MONO       mono fill: · ░ ▒ ▓ █ (auto with NO_COLOR)
  --gpu-index   LMON_GPU_INDEX  GPU index or list for --gpu/--gputemp: 0 or 0,1
  --gpu-list    LMON_GPU_LIST   list GPUs and exit
  --all         LMON_ALL        every available column (pings too, if --ping)
  --fans        LMON_FANS       fan speed, % (Linux: hwmon PWM + GPU)
  --fans-all    LMON_FANS_ALL   one column per fan (Linux)
  --fans-list   LMON_FANS_LIST  list fans and exit
  --gpu-power   LMON_GPU_POWER  GPU power, W (Linux/NVIDIA)
  --nvme        LMON_NVME       NVMe temperature, °C (Linux)
  --disk-io     LMON_DISK_IO    disk latency and queue (Linux)
  --net-rate    LMON_NET_RATE   RX/TX KB/s and network errors (Linux/macOS)
  --disk-rate   LMON_DISK_RATE  disk throughput, MB/s and IOPS (macOS)
  --pressure    LMON_PRESSURE   memory pressure 0/1/2 (macOS)
  --psi         LMON_PSI        memory pressure (Linux)
  --system      LMON_SYSTEM     failed units and reboot-required (Linux)
  --cpu-power   LMON_CPU_POWER  CPU package power, W (Linux, root)
  --nvme-smart  LMON_NVME_SMART NVMe wear, % (Linux, root)
  --config PATH LMON_CONFIG   config file (default: XDG_CONFIG_HOME/lmon/config
                              or ~/.config/lmon/config; Windows: AppData)
  --save-config                save current settings to the config file and exit
  --no-config                  do not read the config file
  --temp-cmd    LMON_TEMP_CMD external command that prints CPU temperature
                              in °C (the first number is used). Needed on
                              Windows where no native API exists; e.g. LHM
                              via PowerShell.

Examples:
  lmon --target 1.1.1.1
  lmon --bars --cpu --batt 30
  LMON_COLS=NGMC lmon --once

Columns unsupported by the OS are hidden automatically (e.g. RUN and C°
on Windows, iowait on macOS) instead of showing «·». At startup lmon
prints what was hidden and what to use instead (--cpu etc.). «·» stays
only for sensors that usually exist but are unavailable right now
(TMP without smctemp, GPU without nvidia-smi). «...» in TUI (999 in --once;
with --symbols also «...») — no ICMP reply:
host, firewall or network. Hints never block the run; disable them
with --no-hints or LMON_NO_HINTS=1.

The first line after start may be inflated: the Wi-Fi radio is waking
up. Values settle after that.

Ping uses the system ping utility (no utility — «·»).
The interval is counted from the start of the cycle, so slow
measurements do not accumulate delay.

Message language: lmon --lang en|ru — otherwise detected automatically
from the locale (LANG/LC_ALL). This help: lmon --lang en help.
`

// helpTextFor выбирает справку по языку сообщений (en — международный
// по умолчанию, ru — русский).
func helpTextFor(lang string) string {
	if lang == "ru" {
		return helpTextRu
	}
	return helpTextEn
}

const (
	reset     = "\x1b[0m"
	grn       = "\x1b[1;32m"
	yel       = "\x1b[1;33m"
	red       = "\x1b[1;31m"
	dim       = "\x1b[2m"
	purple    = "\x1b[38;5;135m" // датчика нет
	purpleBg  = "\x1b[38;5;16;48;5;135m"
	redBright = "\x1b[38;5;196m" // нет ответа
	redBg     = "\x1b[38;5;16;48;5;196m"
)

type config struct {
	target        string
	gw            string
	gwAuto        bool // шлюз определён автоматически — можно переопределить позже
	interval      time.Duration
	iters         int
	once          bool
	jsonOut       bool // --json: machine-readable output for --once/--top
	exitCode      bool // --exit-code: exit 1/2 from thresholds (--once)
	profile       string
	topN          int
	blocks        bool
	hybrid        bool
	compact       bool
	mono          bool // --mono: monochrome fill, works without color
	horizontal    bool
	resizeWindow  bool // --resize-window: responsive table (default on)
	threeColumns  bool // --three-columns: explicit 3-column layout
	labelsFull    bool
	rain          bool
	matrixPalette bool
	cpu           bool
	iowait        bool
	swap          bool
	disk          bool
	diskBusy      bool // --disk-busy: занятость диска (Windows PDH / macOS IOKit)
	batt          bool
	gpu           bool
	gputemp       bool
	cols          []string
	lang          string            // язык help и сообщений: "en" (умолчание) или "ru"
	thresholds    map[string][3]int // --thresholds: пороги цвета по колонкам
	pings         []pingTarget      // --ping NAME=host: именованные пинги
	noHints       bool              // --no-hints / LMON_NO_HINTS: без стартовых подсказок
	tempCmd       string            // --temp-cmd: внешняя команда температуры (°C)
	symbols       bool              // --symbols: «...» вместо 999 в --once
	gpuIdx        []int             // --gpu-index: какие GPU показывать (0 — первая)
	gpuList       bool              // --gpu-list: показать список GPU и выйти
	all           bool              // --all: все доступные колонки
	fans          bool              // --fans: скорость вентиляторов, % (Linux)
	fansAll       bool              // --fans-all: колонка на каждый вентилятор
	fansList      bool              // --fans-list: показать список вентиляторов
	gpuPower      bool              // --gpu-power: GPU power, W
	nvme          bool              // --nvme: NVMe temperature
	diskIO        bool              // --disk-io: await + queue (Linux)
	diskRate      bool              // --disk-rate: disk MB/s + IOPS (macOS)
	pressure      bool              // --pressure: memory pressure (macOS)
	netRate       bool              // --net-rate: RX/TX KB/s + errors
	psi           bool              // --psi: memory pressure
	system        bool              // --system: failed units + reboot required
	cpuPower      bool              // --cpu-power: CPU package W (root/RAPL)
	nvmeSmart     bool              // --nvme-smart: NVMe wear % (root/SMART)
}

// pingTarget — именованная пинг-колонка (--ping VPN=10.8.0.1):
// имя из 2–3 символов становится заголовком колонки.
type pingTarget struct {
	name string
	host string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}

func run(args []string, w io.Writer) int {
	// help/version ловим в любом месте аргументов: и «help», и «--lang ru help»
	for _, a := range args {
		switch a {
		case "help", "-h", "--help":
			// язык справки: токен ru/en среди аргументов (--lang ru help,
			// help ru), иначе — автоопределение по локали
			lang := langFromArgs(args)
			io.WriteString(w, helpTextFor(lang)) // не fmt: в тексте есть %en0, vet примет за формат-директиву
			return 0
		case "--version":
			fmt.Fprintf(w, "lmon %s\n", version)
			return 0
		}
	}

	rest, cf, err := splitConfigFlags(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lmon: %v\n", err)
		return 2
	}
	if !cf.noConfig {
		cfgArgs, err := loadConfigArgs(cf.path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "lmon: %v\n", err)
			return 2
		}
		args = append(cfgArgs, rest...)
	} else {
		args = rest
	}
	cfg, err := parseConfig(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "lmon: %v %s\n", err,
			lmsg(langFromArgs(args), "(see lmon help)", "(см. lmon help)"))
		return 2
	}
	if cf.save {
		if err := writeConfigFile(cfg, cf.path); err != nil {
			fmt.Fprintf(os.Stderr, "lmon: %v\n", err)
			return 1
		}
		fmt.Fprintf(w, "lmon: config saved to %s\n", cf.path)
		return 0
	}

	if cfg.fansList {
		infos := meter.FanList()
		if len(infos) == 0 {
			fmt.Fprintln(os.Stderr, lmsg(cfg.lang, "lmon: no fans found", "lmon: вентиляторы не найдены"))
			return 1
		}
		for i, fi := range infos {
			rpm, pct := "-", "-"
			if fi.RPM >= 0 {
				rpm = fmt.Sprintf("%d", fi.RPM)
			}
			if fi.Percent >= 0 {
				pct = fmt.Sprintf("%d%%", fi.Percent)
			}
			fmt.Fprintf(w, "%d  %s  RPM=%s  %s\n", i, fi.Name, rpm, pct)
		}
		return 0
	}

	if cfg.gpuList {
		lines := meter.GPUList()
		if len(lines) == 0 {
			fmt.Fprintln(os.Stderr, lmsg(cfg.lang, "lmon: no GPUs found", "lmon: видеокарты не найдены"))
			return 1
		}
		for _, l := range lines {
			fmt.Fprintln(w, l)
		}
		return 0
	}

	if cfg.topN > 0 {
		return runTop(cfg, w)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return monitor(ctx, cfg, w)
}

func parseConfig(args []string) (config, error) {
	fs := flag.NewFlagSet("lmon", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	target := fs.String("target", envStr("LMON_TARGET", "8.8.8.8"), "external host")
	gw := fs.String("gw", envStr("LMON_GW", ""), "gateway (auto-detected by default)")
	interval := fs.Float64("interval", envFloat("LMON_INTERVAL", 1), "seconds between lines")
	var blocks, compact, rain bool
	fs.BoolVar(&blocks, "bars", false, "colored bars instead of digits")
	fs.BoolVar(&blocks, "blocks", false, "alias for --bars (legacy name)")
	hybrid := fs.Bool("hybrid", true, "digits on state-colored background (deprecated: default)")
	plain := fs.Bool("plain", false, "digits without colored background (disable hybrid)")
	fs.BoolVar(&compact, "compact", envFlag("LMON_COMPACT"), "one character per column, no gaps")
	mono := fs.Bool("mono", envFlag("LMON_MONO"), "monochrome fill: · ░ ▒ ▓ █ (also auto without color)")
	fs.BoolVar(&rain, "rain", envFlag("LMON_RAIN"), "falling values: headers on top, values fall down")
	matrixPalette := fs.Bool("matrix", envFlag("LMON_MATRIX"), "green matrix palette (works with any mode)")
	horizontal := fs.Bool("horizontal", envFlag("LMON_HORIZONTAL"), "horizontal color timeline (TUI)")
	resizeDefault := true
	if v := os.Getenv("LMON_RESIZE_WINDOW"); v != "" {
		resizeDefault = envFlag("LMON_RESIZE_WINDOW")
	}
	resizeWindow := fs.Bool("resize-window", resizeDefault, "responsive table: all headers on one line (default on)")
	threeColumns := fs.Bool("three-columns", envFlag("LMON_THREE_COLUMNS"), "explicit 3-column table layout")
	labels := fs.String("labels", envStr("LMON_LABELS", "short"), "horizontal labels: full or short")
	lang := fs.String("lang", langAuto(), "message language: en or ru")
	var cpu, iowait, swap, disk, diskBusy, batt, gpu, gputemp bool
	fs.BoolVar(&cpu, "cpu", false, "add CPU usage column")
	fs.BoolVar(&iowait, "iowait", false, "add iowait column (Linux only)")
	fs.BoolVar(&swap, "swap", false, "add swap usage column")
	fs.BoolVar(&disk, "disk", false, "add root disk usage column")
	fs.BoolVar(&diskBusy, "disk-busy", envFlag("LMON_DISK_BUSY"), "add disk busy column (Windows PDH / macOS IOKit)")
	fs.BoolVar(&batt, "batt", false, "add battery charge column")
	fs.BoolVar(&gpu, "gpu", false, "add GPU utilization column")
	fs.BoolVar(&gputemp, "gputemp", false, "add GPU temperature column")
	gpuIdxFlag := fs.String("gpu-index", envStr("LMON_GPU_INDEX", "0"), "GPU index or comma list for --gpu/--gputemp (see --gpu-list)")
	gpuList := fs.Bool("gpu-list", envFlag("LMON_GPU_LIST"), "list available GPUs and exit")
	all := fs.Bool("all", envFlag("LMON_ALL"), "show every available column (pings included if --ping given)")
	fans := fs.Bool("fans", envFlag("LMON_FANS"), "add fan speed column, % (Linux: hwmon PWM + GPU fan)")
	fansAll := fs.Bool("fans-all", envFlag("LMON_FANS_ALL"), "one column per fan (Linux)")
	fansList := fs.Bool("fans-list", envFlag("LMON_FANS_LIST"), "list fans and exit")
	gpuPower := fs.Bool("gpu-power", envFlag("LMON_GPU_POWER"), "add GPU power column (W)")
	nvme := fs.Bool("nvme", envFlag("LMON_NVME"), "add NVMe temperature column")
	diskIO := fs.Bool("disk-io", envFlag("LMON_DISK_IO"), "add disk await and queue columns (Linux)")
	diskRate := fs.Bool("disk-rate", envFlag("LMON_DISK_RATE"), "add disk throughput MB/s and IOPS (macOS)")
	pressure := fs.Bool("pressure", envFlag("LMON_PRESSURE"), "add macOS memory pressure state")
	netRate := fs.Bool("net-rate", envFlag("LMON_NET_RATE"), "add network RX/TX and errors columns")
	psi := fs.Bool("psi", envFlag("LMON_PSI"), "add memory pressure column (PSI)")
	system := fs.Bool("system", envFlag("LMON_SYSTEM"), "add failed units and reboot-required columns")
	cpuPower := fs.Bool("cpu-power", envFlag("LMON_CPU_POWER"), "add CPU package power, W (root/RAPL)")
	nvmeSmart := fs.Bool("nvme-smart", envFlag("LMON_NVME_SMART"), "add NVMe wear, % (root/SMART)")
	colsFlag := fs.String("cols", os.Getenv("LMON_COLS"), "base column set and order, e.g. NG,CSB; --ping names can be placed too (NG,VPN,M)")
	thrFlag := fs.String("thresholds", os.Getenv("LMON_THRESHOLDS"), "per-column color thresholds COL=green/yellow/red (e.g. NET=100/200/500)")
	// --ping повторяемый: копим сырые строки, валидируем после разбора
	var pingsRaw rawList
	if env := os.Getenv("LMON_PING"); env != "" {
		for _, part := range strings.Split(env, ",") {
			_ = pingsRaw.Set(part)
		}
	}
	fs.Var(&pingsRaw, "ping", "named ping column NAME=host, repeatable (e.g. --ping VPN=10.8.0.1)")
	var once bool
	fs.BoolVar(&once, "once", false, "print one line of values and exit (for tmux/status bars)")
	jsonOut := fs.Bool("json", envFlag("LMON_JSON"), "machine-readable JSON (works with --once and --top)")
	exitCode := fs.Bool("exit-code", envFlag("LMON_EXIT_CODE"), "with --once: exit 1 on warning, 2 on critical")
	profile := fs.String("profile", os.Getenv("LMON_PROFILE"), "preset: server, desktop or network")
	topN := fs.Int("top", envInt("LMON_TOP", 0), "show top N processes by CPU and exit")
	noHints := fs.Bool("no-hints", envFlag("LMON_NO_HINTS"), "do not print startup hints about unavailable columns")
	tempCmd := fs.String("temp-cmd", envStr("LMON_TEMP_CMD", ""), "external command that prints CPU temperature (°C)")
	symbols := fs.Bool("symbols", envFlag("LMON_SYMBOLS"), "in --once, show «...» instead of 999 when a host does not answer")

	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	explicitResize := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "resize-window" {
			explicitResize = true
		}
	})
	if once {
		*resizeWindow = false
	}
	if *horizontal && !explicitResize {
		*resizeWindow = false
	}
	if *threeColumns {
		*resizeWindow = true
	}
	if *plain || blocks || compact {
		*hybrid = false
	}
	lg := *lang
	if lg != "en" && lg != "ru" {
		return config{}, fmt.Errorf(lmsg(lg, "--lang=%q: expected en or ru", "--lang=%q: ожидается en или ru"), lg)
	}
	if compact {
		blocks = false // compact already uses one block/glyph per value
		*resizeWindow = false
		*threeColumns = false
	}
	labelsMode := strings.ToLower(strings.TrimSpace(*labels))
	if labelsMode != "full" && labelsMode != "short" {
		return config{}, fmt.Errorf(lmsg(lg, "--labels=%q: expected full or short", "--labels=%q: ожидается full или short"), *labels)
	}
	if *horizontal && (blocks || compact) {
		return config{}, errors.New(lmsg(lg, "--horizontal cannot be combined with --bars/--blocks or --compact", "--horizontal не сочетается с --bars/--blocks или --compact"))
	}
	if *horizontal && once {
		return config{}, errors.New(lmsg(lg, "--horizontal cannot be combined with --once; use the normal --once output", "--horizontal не сочетается с --once; используйте обычный вывод --once"))
	}
	if rain && *horizontal {
		return config{}, errors.New(lmsg(lg, "--rain cannot be combined with --horizontal", "--rain не сочетается с --horizontal"))
	}
	if rain && once {
		return config{}, errors.New(lmsg(lg, "--rain cannot be combined with --once; use the normal --once output", "--rain не сочетается с --once; используйте обычный вывод --once"))
	}
	if *threeColumns && once {
		return config{}, errors.New(lmsg(lg, "--three-columns cannot be combined with --once", "--three-columns не сочетается с --once"))
	}

	if *topN < 0 || *topN > 1000 {
		return config{}, errors.New(lmsg(lg, "--top must be between 1 and 1000", "--top: число от 1 до 1000"))
	}
	if *topN > 0 && once {
		return config{}, errors.New(lmsg(lg, "--top cannot be combined with --once", "--top не сочетается с --once"))
	}
	if *exitCode && !once {
		return config{}, errors.New(lmsg(lg, "--exit-code requires --once", "--exit-code требует --once"))
	}
	if *exitCode && *topN > 0 {
		return config{}, errors.New(lmsg(lg, "--exit-code cannot be combined with --top", "--exit-code не сочетается с --top"))
	}
	if *jsonOut && !once && *topN == 0 {
		return config{}, errors.New(lmsg(lg, "--json requires --once or --top", "--json требует --once или --top"))
	}
	prof := strings.ToLower(strings.TrimSpace(*profile))
	if prof != "" && prof != "server" && prof != "desktop" && prof != "network" {
		return config{}, fmt.Errorf(lmsg(lg, "--profile=%q: expected server, desktop or network", "--profile=%q: ожидается server, desktop или network"), *profile)
	}

	var iters int
	if fs.NArg() > 1 {
		return config{}, errors.New(lmsg(lg, "expected at most one positional argument (line count)", "ожидается не более одного позиционного аргумента (число строк)"))
	}
	if fs.NArg() == 1 {
		n, err := strconv.Atoi(fs.Arg(0))
		if err != nil || n < 0 {
			return config{}, fmt.Errorf(lmsg(lg, "argument %q: expected a line count", "аргумент %q: ожидается число строк"), fs.Arg(0))
		}
		iters = n
	}

	if math.IsNaN(*interval) || math.IsInf(*interval, 0) || *interval <= 0 || *interval > 3600 {
		return config{}, fmt.Errorf(lmsg(lg, "--interval=%v: expected seconds in (0; 3600]", "--interval=%v: нужно число секунд в (0; 3600]"), *interval)
	}
	if err := checkHost(*target, lg); err != nil {
		return config{}, fmt.Errorf("--target: %w", err)
	}

	// gwAuto — режим автоопределения (шлюз не задан вручную), а не факт
	// удачного обнаружения: сеть может появиться и позже.
	gwHost := *gw
	gwAuto := gwHost == ""
	if !gwAuto {
		if err := checkHost(gwHost, lg); err != nil {
			return config{}, fmt.Errorf("--gw: %w", err)
		}
		// NET и GW работают в одном семействе адресов
		if isV6(*target) != isV6(gwHost) {
			return config{}, errors.New(lmsg(lg, "--target and --gw must be both IPv4 or both IPv6", "--target и --gw должны быть оба IPv4 или оба IPv6"))
		}
	}

	// --thresholds / LMON_THRESHOLDS: свои пороги цвета, «NET=100,200,500».
	// Для обычных колонок числа растут (зелёный < жёлтый < красный),
	// для перевёрнутых (батарея) — убывают.
	thr, err := parseThresholds(*thrFlag, lg)
	if err != nil {
		return config{}, err
	}

	// --ping / LMON_PING: именованные пинг-колонки, «VPN=10.8.0.1».
	pings, err := parsePings(pingsRaw, lg)
	if err != nil {
		return config{}, err
	}

	// --profile: готовый набор колонок; явный --cols/LMON_COLS важнее.
	colsArg := *colsFlag
	if prof != "" && colsArg == "" && !*all {
		colsArg = strings.Join(profileColumns(prof), ",")
	}
	// --cols / LMON_COLS: набор и порядок колонок; сюда же можно ставить
	// именованные пинг-колонки из --ping (VPN, DNS…).
	cols, err := parseCols(colsArg, pings, lg)
	if err != nil {
		return config{}, err
	}

	// --gpu-index: один индекс или список для нескольких GPU.
	gpuIdx, err := parseGPUIdx(*gpuIdxFlag, lg)
	if err != nil {
		return config{}, err
	}
	// --all: всё, что можно показать на этой машине, плюс именованные пинги.
	// --cols задаёт вручную — вместе с --all не сочетается.
	if *all {
		if *colsFlag != "" {
			return config{}, errors.New(lmsg(lg,
				"--all and --cols are mutually exclusive",
				"--all и --cols взаимоисключающие"))
		}
		cols = []string{"N", "G", "L", "M", "T", "C", "I", "S", "U", "B", "P", "H", "K", "F",
			"W", "Y", "A", "Q", "R", "J", "E", "Z", "O", "X", "PW", "WR", "DR", "DI", "MP"}
		cpu, iowait, swap, disk, diskBusy, batt, gpu, gputemp = true, true, true, true, true, true, true, true
		*gpuPower, *nvme, *diskIO, *diskRate, *pressure, *netRate, *psi, *system = true, true, true, true, true, true, true, true
		*cpuPower, *nvmeSmart = true, true
		*fans = true
		*fansAll = true
		if len(gpuIdx) > 1 {
			// при нескольких GPU вместо P/H будут динамические G0/G1, T0/T1
			cols = []string{"N", "G", "L", "M", "T", "C", "I", "S", "U", "B", "K", "F",
				"W", "Y", "A", "Q", "R", "J", "E", "Z", "O", "X", "PW", "WR", "DR", "DI", "MP"}
		}
	}
	if len(gpuIdx) > 1 && !gpu && !gputemp {
		return config{}, errors.New(lmsg(lg,
			"--gpu-index with several GPUs: add --gpu and/or --gputemp",
			"--gpu-index с несколькими GPU: добавьте --gpu и/или --gputemp"))
	}

	d := time.Duration(*interval * float64(time.Second))
	if d <= 0 {
		d = time.Second
	}
	return config{target: *target, gw: gwHost, gwAuto: gwAuto, interval: d, iters: iters, cols: cols, once: once, jsonOut: *jsonOut, exitCode: *exitCode, profile: prof, topN: *topN,
		blocks: blocks, hybrid: *hybrid, compact: compact, mono: *mono, horizontal: *horizontal, resizeWindow: *resizeWindow, threeColumns: *threeColumns, labelsFull: labelsMode == "full", rain: rain, matrixPalette: *matrixPalette, cpu: cpu, iowait: iowait, swap: swap, disk: disk, diskBusy: diskBusy, batt: batt,
		gpu: gpu, gputemp: gputemp, lang: lg, thresholds: thr, pings: pings,
		noHints: *noHints, tempCmd: *tempCmd, symbols: *symbols,
		gpuIdx: gpuIdx, gpuList: *gpuList, all: *all, fans: *fans,
		fansAll: *fansAll, fansList: *fansList,
		gpuPower: *gpuPower, nvme: *nvme, diskIO: *diskIO,
		diskRate: *diskRate, pressure: *pressure, netRate: *netRate, psi: *psi, system: *system,
		cpuPower: *cpuPower, nvmeSmart: *nvmeSmart}, nil
}

// rawList — повторяемый флаг: каждое вхождение добавляет строку.
type rawList []string

func (r *rawList) String() string { return strings.Join(*r, ",") }
func (r *rawList) Set(v string) error {
	*r = append(*r, v)
	return nil
}

// isPingName — подходит ли строка как имя именованного пинга:
// 2–3 заглавные буквы/цифры (однобуквенные заняты встроенными колонками).
func isPingName(s string) bool {
	if n := len(s); n < 2 || n > 3 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

// parsePings разбирает «VPN=10.8.0.1»: имя 2–3 символа (однобуквенные
// заняты встроенными колонками), хост — как у --target.
func parsePings(raw rawList, lang string) ([]pingTarget, error) {
	var pings []pingTarget
	seen := map[string]bool{}
	for _, item := range raw {
		kv := strings.SplitN(strings.TrimSpace(item), "=", 2)
		if len(kv) != 2 {
			return nil, fmt.Errorf(lmsg(lang,
				"--ping: expected NAME=host, got %q",
				"--ping: ожидается ИМЯ=хост, получено %q"), item)
		}
		name := strings.ToUpper(strings.TrimSpace(kv[0]))
		host := strings.TrimSpace(kv[1])
		if !isPingName(name) {
			return nil, fmt.Errorf(lmsg(lang,
				"--ping: name %q must be 2-3 letters/digits (single letters are built-in columns)",
				"--ping: имя %q должно быть из 2–3 букв/цифр (однобуквенные заняты встроенными колонками)"), kv[0])
		}
		if seen[name] {
			return nil, fmt.Errorf(lmsg(lang,
				"--ping: name %q given twice",
				"--ping: имя %q указано дважды"), name)
		}
		if err := checkHost(host, lang); err != nil {
			return nil, fmt.Errorf(lmsg(lang, "--ping %s: %v", "--ping %s: %v"), name, err)
		}
		seen[name] = true
		pings = append(pings, pingTarget{name: name, host: host})
	}
	return pings, nil
}

// parseCols разбирает --cols / LMON_COLS. Токены разделяются запятой,
// пробелом или плюсом. Токен-имя пинга (--ping VPN=…) ставится в нужное
// место; одиночные буквы — обычные колонки. Компактная запись без
// разделителей (NGM) работает как раньше; чтобы вставить пинг, отделяй
// его разделителем: NG,VPN,M.
func parseCols(spec string, pings []pingTarget, lang string) ([]string, error) {
	if spec == "" {
		return nil, nil
	}
	pingByName := make(map[string]string, len(pings))
	names := make([]string, 0, len(pings))
	for _, p := range pings {
		pingByName[p.name] = p.name
		names = append(names, p.name)
	}
	seen := map[string]bool{}
	var cols []string
	add := func(id string) error {
		if id == "_" { // пустые столбики могут повторяться
			cols = append(cols, id)
			return nil
		}
		if seen[id] {
			return fmt.Errorf(lmsg(lang, "--cols: column %q listed twice", "--cols: колонка %q указана дважды"), id)
		}
		seen[id] = true
		cols = append(cols, id)
		return nil
	}
	for _, tok := range splitColsSpec(spec) {
		if tok == "_" {
			if err := add("_"); err != nil {
				return nil, err
			}
			continue
		}
		up := strings.ToUpper(tok)
		if name, ok := pingByName[up]; ok {
			if err := add(name); err != nil {
				return nil, err
			}
			continue
		}
		// Многосимвольные штатные колонки (PW, WR) — не компактный набор букв.
		if _, ok := colRegistry[up]; ok && len(up) > 1 {
			if err := add(up); err != nil {
				return nil, err
			}
			continue
		}
		// Токен из нескольких символов, который не имя пинга: это либо
		// компактный набор букв (NGM), либо опечатка/незаданный пинг.
		if len(up) > 1 {
			onlyLetters := true
			for _, r := range up {
				if r == 'D' {
					continue
				}
				if _, ok := colRegistry[string(r)]; !ok {
					onlyLetters = false
					break
				}
			}
			if !onlyLetters {
				hint := "N G L M T C I S U B P H K F W Y A Q R J E Z O X PW WR"
				return nil, fmt.Errorf(lmsg(lang,
					"--cols: unknown column or ping name %q (columns: %s; define a ping first: --ping %s=host)",
					"--cols: неизвестная колонка или имя пинга %q (колонки: %s; пинг нужно сначала задать: --ping %s=host)"), up, hint, up)
			}
		}
		for _, r := range up {
			if r == 'D' { // D — понятная буква для диска, U — историческая
				r = 'U'
			}
			id := string(r)
			if _, ok := colRegistry[id]; !ok {
				hint := "N G L M T C I S U B P H K F W Y A Q R J E Z O X PW WR"
				if len(names) > 0 {
					hint += ", " + strings.Join(names, " ")
				}
				return nil, fmt.Errorf(lmsg(lang,
					"--cols: unknown column %q (available: %s; ping names only after --ping)",
					"--cols: неизвестная колонка %q (есть: %s; имена пингов — только после --ping)"), id, hint)
			}
			if err := add(id); err != nil {
				return nil, err
			}
		}
	}
	if len(cols) == 0 {
		return nil, errors.New(lmsg(lang, "--cols: empty column set", "--cols: пустой набор колонок"))
	}
	return cols, nil
}

// parseThresholds разбирает «NET=100,200,500,RUN=8,16,32»: колонка и три
// порога — зелёный, жёлтый, красный. D принимается как алиас U (диск).
func parseThresholds(spec, lang string) (map[string][3]int, error) {
	none := map[string][3]int{}
	if spec == "" {
		return none, nil
	}
	thr := map[string][3]int{}
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		eq := strings.SplitN(part, "=", 2)
		if len(eq) != 2 {
			return none, fmt.Errorf(lmsg(lang,
				"--thresholds: expected COL=green,yellow,red, got %q",
				"--thresholds: ожидается КОЛОНКА=зелёный,жёлтый,красный, получено %q"), part)
		}
		id := strings.ToUpper(strings.TrimSpace(eq[0]))
		if id == "D" {
			id = "U"
		}
		if _, ok := colRegistry[id]; !ok {
			// можно и имя колонки (NET, GTW, RUN…), не только букву
			for k, r := range colRegistry {
				if strings.ToUpper(strings.TrimSpace(r.head)) == id {
					id = k
					break
				}
			}
		}
		base, ok := colRegistry[id]
		if !ok && !isPingName(id) {
			// не буква, не имя колонки и не имя именованного пинга
			return none, fmt.Errorf(lmsg(lang,
				"--thresholds: unknown column %q (available: N G L M T C I S U B P H K F W Y A Q R J E Z O X PW WR)",
				"--thresholds: неизвестная колонка %q (есть: N G L M T C I S U B P H K F W Y A Q R J E Z O X PW WR)"), eq[0])
		}
		var t [3]int
		ns := strings.Split(eq[1], "/")
		if len(ns) != 3 {
			return none, fmt.Errorf(lmsg(lang,
				"--thresholds: %s: expected three numbers green/yellow/red",
				"--thresholds: %s: ожидается три числа через / — зелёный/жёлтый/красный"), id)
		}
		for i, sv := range ns {
			n, err := strconv.Atoi(strings.TrimSpace(sv))
			if err != nil || n < 0 {
				return none, fmt.Errorf(lmsg(lang,
					"--thresholds: %s: %q is not a non-negative number",
					"--thresholds: %s: %q — не неотрицательное число"), id, sv)
			}
			t[i] = n
		}
		if base.invert {
			if !(t[0] > t[1] && t[1] > t[2]) {
				return none, fmt.Errorf(lmsg(lang,
					"--thresholds: %s is inverted (battery): numbers must decrease",
					"--thresholds: %s перевёрнута (батарея): числа должны убывать"), id)
			}
		} else if !(t[0] < t[1] && t[1] < t[2]) {
			return none, fmt.Errorf(lmsg(lang,
				"--thresholds: %s: numbers must increase (green < yellow < red)",
				"--thresholds: %s: числа должны расти (зелёный < жёлтый < красный)"), id)
		}
		thr[id] = t
	}
	return thr, nil
}

// checkHost допускает IPv4-адрес или DNS-имя; остальное (пустая строка,
// аргумент, начинающийся с «-», пробелы, управляющие символы) — ошибка:
// значение попадает в argv системного ping.
func checkHost(h, lang string) error {
	if h == "" {
		return errors.New(lmsg(lang, "empty value", "пустое значение"))
	}
	if strings.HasPrefix(h, "-") {
		return fmt.Errorf(lmsg(lang, "%q starts with a hyphen", "%q начинается с дефиса"), h)
	}
	if ip, err := netip.ParseAddr(h); err == nil {
		switch {
		case ip.Is4():
			return nil
		case ip.Is4In6():
			return errors.New(lmsg(lang, "IPv4-mapped IPv6 is not supported — use a plain IPv4", "IPv4-mapped IPv6 не поддерживается — укажи обычный IPv4"))
		}
		return nil // IPv6-литерал, в том числе с зоной: fe80::1%en0
	}
	for _, r := range h {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.' || r == '-' || r == '_':
		default:
			return fmt.Errorf(lmsg(lang, "invalid character %q", "недопустимый символ %q"), r)
		}
	}
	return nil
}

// langAuto определяет язык сообщений по локали пользователя
// (LC_ALL → LC_MESSAGES → LANG): начинается с "ru" — русский,
// иначе английский.
func langAuto() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			if strings.HasPrefix(strings.ToLower(v), "ru") {
				return "ru"
			}
			return "en"
		}
	}
	return "en"
}

// lmsg выбирает сообщение по языку: en — международное умолчание, ru — русское.
func lmsg(lang, en, ru string) string {
	if lang == "ru" {
		return ru
	}
	return en
}

// langFromArgs ищет язык до разбора флагов: --lang=en | --lang en | голый
// токен ru/en («help ru»), чтобы help и сообщения об ошибках звучали
// на выбранном пользователем языке.
func langFromArgs(args []string) string {
	bare := ""
	for i, a := range args {
		v := strings.TrimLeft(a, "-")
		if eq := strings.TrimPrefix(v, "lang="); eq != v {
			if eq == "ru" || eq == "en" {
				return eq
			}
		}
		if v == "lang" && i+1 < len(args) && (args[i+1] == "ru" || args[i+1] == "en") {
			return args[i+1]
		}
		if (a == "ru" || a == "en") && bare == "" {
			bare = a
		}
	}
	if bare != "" {
		return bare
	}
	return langAuto()
}

func isV6(host string) bool {
	a, err := netip.ParseAddr(host)
	return err == nil && a.Is6() && !a.Is4In6()
}

func envStr(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// envFlag читает булеву настройку из окружения: 1/true/yes/on — включено.
func envFlag(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// envInt читает целое из окружения; отрицательные/мусор — значение по умолчанию.
func envInt(name string, def int) int {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return n
		}
	}
	return def
}

func envFloat(name string, def float64) float64 {
	if v := os.Getenv(name); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			return f
		}
	}
	return def
}

func monitor(ctx context.Context, cfg config, w io.Writer) int {
	if cfg.matrixPalette {
		initMatrixSet()
	}
	if len(cfg.gpuIdx) > 0 {
		meter.SetGPUIndex(cfg.gpuIdx[0])
	}
	// шлюз нужен только если показывается колонка GW
	cols, dropped := layoutWithDropped(cfg, runtime.GOOS)
	wantGW := false
	for _, r := range cols {
		if r.id == "G" {
			wantGW = true
			break
		}
	}
	if wantGW {
		refreshGateway(&cfg, meter.DefaultGateway)
	}

	// разовый вывод значений одной строкой — для tmux-статусбара и скриптов:
	// без ANSI, без заголовка, без изменения режима терминала.
	// Подсказки — в stderr, чтобы не засорять машиночитаемый stdout.
	if cfg.once {
		rs := measure(ctx, cfg)
		if !cfg.noHints {
			printHints(os.Stderr, startupHints(cfg, rs, runtime.GOOS, dropped))
		}
		// Цвет — как у обычного вывода: включаем только на терминале.
		// В пайп/tmux строка остаётся чистым текстом (скрипты не ломаются).
		tty := stdoutIsTTY() && w == io.Writer(os.Stdout)
		if cfg.jsonOut {
			if err := writeJSONOnce(w, rs); err != nil {
				fmt.Fprintf(os.Stderr, "lmon: %v\n", err)
				return 1
			}
			if cfg.exitCode {
				return exitCodeFor(rs)
			}
			return 0
		}
		// JSON не должен включать скрытый termSetup/ANSI.
		fmt.Fprintln(w, newOnceUI(w, cfg, tty).dataRow(rs))
		if cfg.exitCode {
			return exitCodeFor(rs)
		}
		return 0
	}

	if cfg.horizontal && !cfg.resizeWindow {
		if !stdoutIsTTY() {
			fmt.Fprintln(os.Stderr, lmsg(cfg.lang, "lmon: --horizontal requires a terminal", "lmon: --horizontal требует терминал"))
			return 2
		}
		return monitorHorizontal(ctx, cfg, w, dropped)
	}

	termSetup()
	defer termRestore()

	tty := stdoutIsTTY()
	color := colorAllowed(tty) && !cfg.mono
	u := &ui{w: w, tty: tty, color: color, mono: monoWanted(cfg, color), resizeWindow: cfg.resizeWindow, threeColumns: cfg.threeColumns, horizontal: cfg.horizontal, blocks: cfg.blocks, hybrid: cfg.hybrid, compact: cfg.compact, matrix: cfg.matrixPalette, rain: cfg.rain, symbols: true, lang: cfg.lang, baseRS: cols}
	if cfg.compact {
		u.head, u.sep = headerOfCompact(cols)
	} else {
		u.head, u.sep = headerOf(cols)
	}

	defer u.restore()
	u.setup()
	if !cfg.resizeWindow {
		u.warnIfNarrow()
	}

	// Первый замер — он же основа стартовых подсказок: какая колонка не
	// дала данных, почему и что сделать. Подсказки печатаются один раз,
	// не блокируют запуск и не мешают закреплённому заголовку.
	first := measure(ctx, cfg)
	if !cfg.noHints {
		if hs := startupHints(cfg, first, runtime.GOOS, dropped); len(hs) > 0 {
			// В адаптивной таблице нет области данных для прокрутки:
			// подсказки сдвинули бы сетку. Их можно отключить --no-hints.
			if tty && !cfg.resizeWindow {
				u.note(hs)
			} else if !tty {
				printHints(os.Stderr, hs)
			}
		}
	}
	u.emit(first)
	if cfg.iters > 0 && cfg.iters <= 1 {
		return 0
	}

	// интервал — от строки к строке (nextTick): долгое измерение замедляет
	// каденс, но «задолженные» тики не отдаются пачкой — каденс ровный
	ticker := time.NewTicker(cfg.interval)
	defer ticker.Stop()

	// сеть меняется (Wi-Fi↔Ethernet, VPN) — переопределяем шлюз, но не чаще раза в 30 с
	refreshGW := time.NewTicker(30 * time.Second)
	defer refreshGW.Stop()

	for it := 2; ; it++ {
		select {
		case <-ctx.Done():
			return 130
		default:
		}
		select {
		case <-refreshGW.C:
			refreshGateway(&cfg, meter.DefaultGateway)
		default:
		}
		u.maybeResize()
		u.emit(measure(ctx, cfg))
		if cfg.iters > 0 && it >= cfg.iters {
			return 0
		}
		if err := nextTick(ctx, ticker, cfg.interval); err != nil {
			return 130
		}
	}
}

// monitorHorizontal — TUI-режим «параметр = строка, время = вправо».
func monitorHorizontal(ctx context.Context, cfg config, w io.Writer, dropped []droppedColumn) int {
	termSetup()
	defer termRestore()
	v := newHView(w, cfg, true)
	v.setup()
	defer v.restore()

	first := measure(ctx, cfg)
	if !cfg.noHints {
		if hs := startupHints(cfg, first, runtime.GOOS, dropped); len(hs) > 0 {
			printHints(os.Stderr, hs)
		}
	}
	v.add(first)
	v.draw(first)
	if cfg.iters > 0 && cfg.iters <= 1 {
		return 0
	}
	ticker := time.NewTicker(cfg.interval)
	defer ticker.Stop()
	refreshGW := time.NewTicker(30 * time.Second)
	defer refreshGW.Stop()
	for it := 2; ; it++ {
		select {
		case <-ctx.Done():
			return 130
		default:
		}
		select {
		case <-refreshGW.C:
			refreshGateway(&cfg, meter.DefaultGateway)
		default:
		}
		v.resize()
		rs := measure(ctx, cfg)
		v.add(rs)
		v.draw(rs)
		if cfg.iters > 0 && it >= cfg.iters {
			return 0
		}
		if err := nextTick(ctx, ticker, cfg.interval); err != nil {
			return 130
		}
	}
}

func colorAllowed(tty bool) bool {
	return tty && os.Getenv("NO_COLOR") == ""
}

func monoWanted(cfg config, color bool) bool {
	return cfg.mono || (!color && (cfg.blocks || cfg.compact))
}

// newOnceUI собирает ui для --once: tty передаётся явно, чтобы цвет
// включался ровно на терминале и не зависел от os.Stdout в тестах.
func newOnceUI(w io.Writer, cfg config, tty bool) *ui {
	color := colorAllowed(tty) && !cfg.mono
	return &ui{
		w:       w,
		tty:     tty,
		color:   color,
		mono:    monoWanted(cfg, color),
		blocks:  cfg.blocks,
		hybrid:  cfg.hybrid,
		compact: cfg.compact,
		matrix:  cfg.matrixPalette,
		symbols: cfg.symbols,
		lang:    cfg.lang,
	}
}

// printHints печатает стартовые подсказки вне TUI: в --once, при выводе в
// пайп и в любой ситуации, когда stdout должен остаться машиночитаемым.
func printHints(w io.Writer, hints []startupHint) {
	for _, h := range hints {
		fmt.Fprintf(w, "lmon: %s\n", h.title)
		if h.detail != "" {
			fmt.Fprintf(w, "      %s\n", h.detail)
		}
	}
}

// nextTick перезапускает тикер после выведенной строки: интервал
// отсчитывается от строки к строке. За долгое измерение (таймаут пинга)
// тикер успевает натикать «задолженные» тики — без перезапуска они
// отдаются сразу, и строки догоняют друг друга пачками.
func nextTick(ctx context.Context, t *time.Ticker, d time.Duration) error {
	t.Reset(d)
	// Reset не выбрасывает тик, накопившийся в буфере канала за время
	// долгого измерения (поймано тестом TestNextTickSpacing) — выкидываем сами
	select {
	case <-t.C:
	default:
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// pingBudget ограничивает одно измерение пинга в зависимости от периода
// обновления: удвоенный интервал, но не меньше 1.5с и не больше 4с
// (4с — внешний предел exec-контекста в netping). При --interval 5
// и больше ограничение фактически не действует.
func pingBudget(interval time.Duration) time.Duration {
	b := 2 * interval
	if b < 1500*time.Millisecond {
		b = 1500 * time.Millisecond
	}
	return min(b, 4*time.Second)
}

// pingValue переводит состояние измерения в значение колонки:
// valid — задержка, unreachable — 999, unavailable — «·» (-1).
func pingValue(r netping.Result) int {
	switch r.State {
	case netping.StateValid:
		return r.ValueMS
	case netping.StateUnreachable:
		return 999
	default:
		return -1
	}
}

// refreshGateway обновляет автоматически определяемый шлюз: появление,
// смена и исчезновение обрабатываются одинаково; ручной --gw не трогаем.
func refreshGateway(cfg *config, detect func(string) (string, error)) {
	if !cfg.gwAuto {
		return
	}
	if gw, err := detect(cfg.target); err == nil && gw != "" {
		cfg.gw = gw
	} else {
		cfg.gw = "" // шлюза сейчас нет — колонка GW покажет «·»
	}
}

// reading — одно измерение: значение, пороги цвета и оформление колонки.
// Пороги: green/yellow — как в цифровом режиме, red — точка, где градиент
// блоков становится полностью красным. v < 0 — датчика нет («·»).
type reading struct {
	id                 string
	head               string
	v                  int
	green, yellow, red int
	invert             bool   // больше — лучше (батарея)
	blank              bool   // пустой столбик-разделитель из --cols (NG,,M)
	glyph              string // --matrix: замороженные символы этого замера
}

// colRegistry — все известные колонки; ключ — однобуквенный id из --cols.
var colRegistry = map[string]reading{
	"N":  {id: "N", head: "NET", green: 50, yellow: 150, red: 300},
	"G":  {id: "G", head: "GTW", green: 10, yellow: 50, red: 100},
	"L":  {id: "L", head: "RUN", green: 4, yellow: 8, red: 16},
	"M":  {id: "M", head: "MEM", green: 60, yellow: 85, red: 97},
	"T":  {id: "T", head: " C°", green: 60, yellow: 75, red: 90},
	"C":  {id: "C", head: "CPU", green: 50, yellow: 80, red: 100},
	"I":  {id: "I", head: "IOW", green: 5, yellow: 20, red: 50},
	"S":  {id: "S", head: "SWP", green: 30, yellow: 70, red: 100},
	"U":  {id: "U", head: "DSK", green: 80, yellow: 90, red: 100},
	"B":  {id: "B", head: "BAT", green: 50, yellow: 20, red: 0, invert: true},
	"P":  {id: "P", head: "GPU", green: 50, yellow: 85, red: 100},
	"H":  {id: "H", head: " G°", green: 60, yellow: 80, red: 90},
	"K":  {id: "K", head: "I/O", green: 60, yellow: 85, red: 100},      // диск занят (Windows, PDH)
	"F":  {id: "F", head: "FAN", green: 60, yellow: 85, red: 100},      // вентиляторы, % (Linux)
	"W":  {id: "W", head: "GPW", green: 100, yellow: 150, red: 170},    // GPU power, W
	"Y":  {id: "Y", head: "NVM", green: 60, yellow: 75, red: 90},       // NVMe temp, °C
	"A":  {id: "A", head: "LAT", green: 10, yellow: 50, red: 100},      // disk await, ms
	"Q":  {id: "Q", head: "QUE", green: 1, yellow: 4, red: 8},          // disk queue
	"DR": {id: "DR", head: " DR", green: 100, yellow: 300, red: 600},   // disk MB/s (macOS)
	"DI": {id: "DI", head: " DI", green: 500, yellow: 2000, red: 5000}, // disk IOPS (macOS)
	"MP": {id: "MP", head: "MPS", green: 0, yellow: 1, red: 2},         // memory pressure 0/1/2
	"R":  {id: "R", head: " RX", green: 100, yellow: 1000, red: 5000},  // net RX, KB/s
	"J":  {id: "J", head: " TX", green: 100, yellow: 1000, red: 5000},  // net TX, KB/s
	"E":  {id: "E", head: "ERR", green: 0, yellow: 1, red: 10},         // net errors/drops per s
	"Z":  {id: "Z", head: "PSI", green: 10, yellow: 40, red: 70},       // memory pressure avg10, %
	"O":  {id: "O", head: "SVC", green: 0, yellow: 1, red: 5},          // failed systemd units
	"X":  {id: "X", head: "UPD", green: 0, yellow: 1, red: 5},          // reboot/updates required
	"PW": {id: "PW", head: "PWR", green: 40, yellow: 65, red: 85},      // CPU package, W (root/RAPL)
	"WR": {id: "WR", head: "WEA", green: 20, yellow: 50, red: 80},      // NVMe wear, % (root/SMART)
}

// layout возвращает колонки в порядке вывода; значения заполнит sampleRow.
// --cols задаёт набор и порядок целиком; без него — базовые колонки
// плюс включённые флагами.
func requestedLayout(cfg config) []reading {
	base := []string{"N", "G", "C", "L", "M", "T", "U", "S"}
	if len(cfg.cols) > 0 {
		base = cfg.cols
	}
	rs := make([]reading, 0, len(base)+5)
	for _, id := range base {
		if id == "_" {
			rs = append(rs, reading{id: "_", head: "   ", blank: true})
			continue
		}
		r, ok := columnByID(id, cfg.pings)
		if !ok {
			continue // не должно случаться: --cols проверен парсером
		}
		rs = append(rs, r)
	}
	// флаги добавляют колонки справа; уже указанные в --cols не дублируются
	add := func(id string, on bool) {
		if !on {
			return
		}
		for _, r := range rs {
			if r.id == id {
				return
			}
		}
		rs = append(rs, colRegistry[id])
	}
	add("C", cfg.cpu)
	add("I", cfg.iowait)
	add("S", cfg.swap)
	add("U", cfg.disk)
	add("K", cfg.diskBusy)
	add("F", cfg.fans)
	add("B", cfg.batt)
	add("W", cfg.gpuPower)
	add("Y", cfg.nvme)
	add("A", cfg.diskIO)
	add("Q", cfg.diskIO)
	add("DR", cfg.diskRate)
	add("DI", cfg.diskRate)
	add("MP", cfg.pressure)
	add("R", cfg.netRate)
	add("J", cfg.netRate)
	add("E", cfg.netRate)
	add("Z", cfg.psi)
	add("O", cfg.system)
	add("X", cfg.system)
	add("PW", cfg.cpuPower)
	add("WR", cfg.nvmeSmart)
	if cfg.fansAll {
		for i, fi := range meter.FanList() {
			id, head := fmt.Sprintf("F%d", i+1), fmt.Sprintf("%3s", "F"+strconv.Itoa(i+1))
			green, yellow, red := 150, 250, 400 // RPM/10
			if fi.Kind == "pct" {
				green, yellow, red = 60, 85, 100
			}
			if strings.HasPrefix(fi.Name, "GPU ") {
				id, head = "GF", "GF"
				green, yellow, red = 60, 85, 100
			}
			addR := func(r reading) {
				for _, x := range rs {
					if x.id == r.id {
						return
					}
				}
				rs = append(rs, r)
			}
			addR(reading{id: id, head: head, green: green, yellow: yellow, red: red})
		}
	}
	if len(cfg.gpuIdx) <= 1 {
		add("P", cfg.gpu)
		add("H", cfg.gputemp)
	} else {
		// несколько GPU: по колонке на каждую (G0/G1 — загрузка, T0/T1 — температура)
		addR := func(r reading) {
			for _, x := range rs {
				if x.id == r.id {
					return
				}
			}
			rs = append(rs, r)
		}
		for _, idx := range cfg.gpuIdx {
			if cfg.gpu {
				addR(reading{id: fmt.Sprintf("G%d", idx), head: fmt.Sprintf("%3s", "G"+strconv.Itoa(idx)), green: 50, yellow: 85, red: 100})
			}
			if cfg.gputemp {
				addR(reading{id: fmt.Sprintf("T%d", idx), head: fmt.Sprintf("%3s", "T"+strconv.Itoa(idx)), green: 60, yellow: 80, red: 90})
			}
		}
	}
	// именованные пинги, не указанные в --cols, — справа, порогами как у NET
	for _, p := range cfg.pings {
		r := pingReading(p)
		exists := false
		for _, x := range rs {
			if x.id == r.id {
				exists = true
				break
			}
		}
		if !exists {
			rs = append(rs, r)
		}
	}
	applyThresholds(rs, runtime.NumCPU(), cfg.thresholds)
	return rs
}

// columnByID находит колонку по букве или имени пинга.
func columnByID(id string, pings []pingTarget) (reading, bool) {
	if r, ok := colRegistry[id]; ok {
		return r, true
	}
	for _, p := range pings {
		if p.name == id {
			return pingReading(p), true
		}
	}
	return reading{}, false
}

// pingReading — колонка именованного пинга; пороги как у NET.
func pingReading(p pingTarget) reading {
	return reading{id: p.name, head: fmt.Sprintf("%3s", p.name), green: 50, yellow: 150, red: 300}
}

// tempValue берёт температуру из внешней команды (--temp-cmd), если она
// задана, иначе из штатного датчика ОС.
var (
	extTempMu   sync.Mutex
	extTemp     *meter.CmdTemp
	extTempSpec string
)

func tempValue(cfg config) int {
	if cfg.tempCmd == "" {
		return meter.TempC()
	}
	extTempMu.Lock()
	if extTemp == nil || extTempSpec != cfg.tempCmd {
		extTemp = meter.NewCmdTemp(cfg.tempCmd, 2*time.Second)
		extTempSpec = cfg.tempCmd
	}
	inst := extTemp
	extTempMu.Unlock()
	return inst.TempC()
}

// layout — колонки с учётом возможностей ОС: то, что в системе не
// измерить (RUN/C° в Windows и т. п.), не показывается вовсе.
func layout(cfg config) []reading {
	rs, _ := layoutWithDropped(cfg, runtime.GOOS)
	return rs
}

// layoutWithDropped возвращает видимые колонки и список скрытых: скрытые
// объясняются стартовой подсказкой, чтобы «·» не выглядел поломкой.
func layoutWithDropped(cfg config, goos string) ([]reading, []droppedColumn) {
	rs := requestedLayout(cfg)
	out := make([]reading, 0, len(rs))
	var dropped []droppedColumn
	for _, r := range rs {
		supported := columnSupportedByOS(r.id, goos)
		if r.id == "T" && cfg.tempCmd != "" {
			supported = true // температура из внешней команды
		}
		if supported {
			out = append(out, r)
			continue
		}
		dropped = append(dropped, droppedColumn{id: r.id, head: r.head, reason: supportedReason(r.id)})
	}
	if len(out) == 0 {
		// все запрошенные колонки недоступны — не оставляем пустой экран
		out = append(out, colRegistry["M"])
	}
	return out, dropped
}

// applyThresholds подгоняет пороги цвета под конкретную машину и владельца:
//   - RUN (load average) красится по числу ядер: load — это длина очереди,
//     поэтому «все ядра заняты» — ещё норма (практика мониторинга:
//     предупреждают при 0.7–1.0×ядер, критично при 1.5–2×ядер;
//     мы берём зелёный ≤ ядер, жёлтый ≤ 2×ядер, красный выше);
//   - явное --thresholds перекрывает любые умолчания, включая ядра.
func applyThresholds(rs []reading, cores int, thr map[string][3]int) {
	if cores < 1 {
		cores = 1
	}
	for i := range rs {
		if t, ok := thr[rs[i].id]; ok {
			rs[i].green, rs[i].yellow, rs[i].red = t[0], t[1], t[2]
			continue
		}
		if rs[i].id == "L" {
			rs[i].green = cores
			rs[i].yellow = 2 * cores
			rs[i].red = 4 * cores
		}
	}
}

// severity нормирует значение в 0..1 (0 — зелёный, 1 — красный) для блоков.
func (r reading) severity() float64 {
	if r.invert { // батарея: полный заряд — зелёный, разряд — к красному
		switch {
		case r.v >= r.green:
			return 0
		case r.v <= 0:
			return 1
		}
		return float64(r.green-r.v) / float64(r.green)
	}
	switch {
	case r.v <= r.green:
		return 0
	case r.v <= r.yellow:
		return 0.5 * float64(r.v-r.green) / float64(r.yellow-r.green)
	case r.v >= r.red:
		return 1
	}
	return 0.5 + 0.5*float64(r.v-r.yellow)/float64(r.red-r.yellow)
}

func measure(ctx context.Context, cfg config) []reading {
	rs := layout(cfg)
	need := func(id string) bool {
		for _, r := range rs {
			if r.id == id {
				return true
			}
		}
		return false
	}

	// Медленные измерения — параллельно, каждый со своим каналом,
	// чтобы значения не перепутались, а цикл не длился сумму задержек.
	// Бюджет пинга привязан к периоду обновления: при коротком интервале
	// мёртвый хост быстрее помечается 999, строка не ждёт полных таймаутов.
	budget := pingBudget(cfg.interval)
	vals := make(map[string]int, len(rs))
	var netCh, gwCh chan netping.Result
	if need("N") {
		netCh = make(chan netping.Result, 1)
		go func() { netCh <- netping.Latency(ctx, cfg.target, budget) }()
	}
	if need("G") {
		if cfg.gw == "" { // шлюз не определился — датчика нет
			vals["G"] = -1
		} else {
			gwCh = make(chan netping.Result, 1)
			go func() { gwCh <- netping.Latency(ctx, cfg.gw, budget) }()
		}
	}
	// именованные пинги (--ping VPN=10.8.0.1): каждый — своя колонка и канал
	pingChs := make(map[string]chan netping.Result, len(cfg.pings))
	for _, p := range cfg.pings {
		if need(p.name) {
			ch := make(chan netping.Result, 1)
			pingChs[p.name] = ch
			go func(ch chan netping.Result, host string) { ch <- netping.Latency(ctx, host, budget) }(ch, p.host)
		}
	}
	var cpuCh chan int
	if need("C") || need("I") {
		cpuCh = make(chan int, 2)
		go func() { a, i := meter.CPUSample(); cpuCh <- a; cpuCh <- i }()
	}

	// быстрые метрики — считаем только то, что показывается
	if netCh != nil {
		vals["N"] = pingValue(<-netCh)
	}
	if gwCh != nil {
		vals["G"] = pingValue(<-gwCh)
	}
	for name, ch := range pingChs {
		vals[name] = pingValue(<-ch)
	}
	if need("L") {
		if load, err := meter.LoadAvg(); err == nil {
			vals["L"] = int(load)
		} else {
			vals["L"] = -1
		}
	}
	if need("M") {
		vals["M"] = meter.MemPercent()
	}
	if need("T") {
		vals["T"] = tempValue(cfg)
	}
	if cpuCh != nil {
		vals["C"], vals["I"] = <-cpuCh, <-cpuCh
	}
	if need("S") {
		vals["S"] = meter.SwapPercent()
	}
	if need("U") {
		vals["U"] = meter.DiskPercent()
	}
	if need("K") {
		vals["K"] = meter.DiskBusyPercent()
	}
	if need("F") {
		vals["F"] = meter.FanPercent()
	}
	if need("W") {
		vals["W"] = meter.GPUPowerW()
	}
	if need("Y") {
		vals["Y"] = meter.NVMeTempC()
	}
	if need("A") || need("Q") {
		a, q := meter.DiskIO()
		vals["A"], vals["Q"] = a, q
	}
	if need("DR") || need("DI") {
		mb, iops := meter.DiskRate()
		vals["DR"], vals["DI"] = mb, iops
	}
	if need("MP") {
		vals["MP"] = meter.MemoryPressure()
	}
	if need("R") || need("J") || need("E") {
		rx, tx, e := meter.NetRate()
		vals["R"], vals["J"], vals["E"] = rx, tx, e
	}
	if need("Z") {
		vals["Z"] = meter.PSIMemory()
	}
	if need("O") {
		vals["O"] = meter.FailedUnits()
	}
	if need("X") {
		vals["X"] = meter.RebootRequired()
	}
	if need("PW") {
		vals["PW"] = meter.CPUPowerW()
	}
	if need("WR") {
		vals["WR"] = meter.NVMeWearPct()
	}
	if cfg.fansAll {
		valsList := meter.FanValues()
		for i, fi := range meter.FanList() {
			id := fmt.Sprintf("F%d", i+1)
			if strings.HasPrefix(fi.Name, "GPU ") {
				id = "GF"
			}
			if i < len(valsList) && need(id) {
				vals[id] = valsList[i]
			}
		}
	}
	if need("B") {
		vals["B"] = meter.BatteryPercent()
	}
	if len(cfg.gpuIdx) <= 1 {
		idx := 0
		if len(cfg.gpuIdx) == 1 {
			idx = cfg.gpuIdx[0]
		}
		if need("P") {
			vals["P"] = meter.GPUPercentAt(idx)
		}
		if need("H") {
			vals["H"] = meter.GPUTempCAt(idx)
		}
	} else {
		for _, idx := range cfg.gpuIdx {
			if need(fmt.Sprintf("G%d", idx)) {
				vals[fmt.Sprintf("G%d", idx)] = meter.GPUPercentAt(idx)
			}
			if need(fmt.Sprintf("T%d", idx)) {
				vals[fmt.Sprintf("T%d", idx)] = meter.GPUTempCAt(idx)
			}
		}
	}
	for i := range rs {
		rs[i].v = vals[rs[i].id] // отсутствует в map → 0 не бывает: need() покрыл все
	}

	return rs
}

// hcell — одно деление горизонтальной ленты: уровень 0..1 и особое состояние.
type hcell struct {
	sev   float64
	state int // 0 — обычное, -1 — нет датчика, 999 — нет ответа
	glyph rune
}

// hview — горизонтальный цветной режим: параметр = строка, время = вправо.
type hview struct {
	w       io.Writer
	tty     bool
	color   bool
	full    bool // полные подписи (--labels full)
	matrix  bool
	lang    string
	rows    int
	cols    int
	order   []string
	history map[string][]hcell
	glyphs  map[string]int
}

func newHView(w io.Writer, cfg config, tty bool) *hview {
	v := &hview{
		w:       w,
		tty:     tty,
		color:   tty && os.Getenv("NO_COLOR") == "",
		full:    cfg.labelsFull,
		matrix:  cfg.matrixPalette,
		lang:    cfg.lang,
		rows:    termRows(),
		cols:    termCols(),
		history: map[string][]hcell{},
		glyphs:  map[string]int{},
	}
	if v.rows <= 0 {
		v.rows = 24
	}
	if v.cols <= 0 {
		v.cols = 80
	}
	return v
}

func (v *hview) setup() {
	if v.tty {
		fmt.Fprint(v.w, "\x1b[?25l\x1b[2J\x1b[H")
	}
}

func (v *hview) restore() {
	if v.tty {
		fmt.Fprint(v.w, "\x1b[0m\x1b[?25h\n")
	}
}

func (v *hview) resize() {
	r, c := termRows(), termCols()
	if r > 0 {
		v.rows = r
	}
	if c > 0 {
		v.cols = c
	}
}

// add добавляет новый замер в ленты; показываются только поместившиеся строки.
func (v *hview) add(rs []reading) {
	if v.glyphs == nil {
		v.glyphs = map[string]int{}
	}
	visible := make([]reading, 0, len(rs))
	for _, r := range rs {
		if r.blank {
			continue
		}
		if len(visible) >= v.rows {
			break
		}
		visible = append(visible, r)
	}
	v.order = v.order[:0]
	used := map[rune]bool{}
	for _, r := range visible {
		v.order = append(v.order, r.id)
		cell := hcell{state: 0}
		switch {
		case r.v < 0:
			cell.state = -1
		case r.v == 999:
			cell.state = 999
		default:
			cell.sev = r.severity()
		}
		if cell.state != -1 {
			sev := cell.sev
			if cell.state == 999 {
				sev = 1
			}
			cell.glyph = matrixGlyphFor(sev, used)
		}
		h := append([]hcell{cell}, v.history[r.id]...)
		if len(h) > v.cols {
			h = h[:v.cols]
		}
		v.history[r.id] = h
	}
}

func (v *hview) lines(rs []reading) []string {
	// rs — замеры для подписей/порядка; history уже накоплена в add.
	visible := make([]reading, 0, len(rs))
	for _, r := range rs {
		if r.blank {
			continue
		}
		if len(visible) >= v.rows {
			break
		}
		visible = append(visible, r)
	}
	if len(visible) == 0 {
		return nil
	}
	labels := make([]string, len(visible))
	labelW := 1
	for i, r := range visible {
		labels[i] = hLabel(r, v.full)
		if n := len([]rune(labels[i])); n > labelW {
			labelW = n
		}
	}
	if max := v.cols / 2; max > 0 && labelW > max {
		labelW = max
	}
	barW := v.cols - labelW - 1
	if barW < 1 {
		barW = 1
	}
	out := make([]string, 0, len(visible))
	for i, r := range visible {
		lab := labels[i]
		lr := []rune(lab)
		if len(lr) > labelW {
			lr = lr[:labelW]
		}
		lab = string(lr) + strings.Repeat(" ", labelW-len(lr))
		var b strings.Builder
		if v.color {
			b.WriteString(dim)
		}
		b.WriteString(lab)
		if v.color {
			b.WriteString(reset)
		}
		b.WriteByte(' ')
		hist := v.history[r.id]
		for j := 0; j < barW; j++ {
			if j >= len(hist) {
				b.WriteByte(' ')
				continue
			}
			c := hist[j]
			if v.matrix {
				if c.state == -1 {
					b.WriteByte(' ')
					continue
				}
				sev := c.sev
				if c.state == 999 {
					sev = 1
				}
				g := string(c.glyph)
				if g == "\x00" || c.glyph == 0 {
					g = string(runeGlyph(sev, j))
				}
				if v.color {
					b.WriteString("\x1b[38;5;46m" + g + reset)
				} else {
					b.WriteString(g)
				}
				continue
			}
			if !v.color {
				b.WriteString("█")
				continue
			}
			switch c.state {
			case -1:
				b.WriteString(purple + "█" + reset)
			case 999:
				b.WriteString(redBright + "█" + reset)
			default:
				b.WriteString(fgSev(c.sev, false) + "█" + reset)
			}
		}
		out = append(out, b.String())
	}
	return out
}

func (v *hview) draw(rs []reading) {
	lines := v.lines(rs)
	if !v.tty {
		for _, l := range lines {
			fmt.Fprintln(v.w, l)
		}
		return
	}
	fmt.Fprint(v.w, "\x1b[H")
	for i, l := range lines {
		fmt.Fprintf(v.w, "\x1b[%d;1H\x1b[2K%s", i+1, l)
	}
	// стереть остаток экрана, если строк стало меньше
	fmt.Fprintf(v.w, "\x1b[%d;1H\x1b[0J", len(lines)+1)
}

// hLabel — подпись строки в горизонтальном режиме.
func hLabel(r reading, full bool) string {
	if !full {
		return compactLabel(r)
	}
	switch r.id {
	case "N":
		return "Network"
	case "G":
		return "Gateway"
	case "L":
		return "CPU load"
	case "M":
		return "Memory"
	case "T":
		return "CPU temp"
	case "C":
		return "CPU"
	case "I":
		return "iowait"
	case "S":
		return "Swap"
	case "U":
		return "Disk"
	case "B":
		return "Battery"
	case "P":
		return "GPU"
	case "H":
		return "GPU temp"
	case "K":
		return "Disk I/O"
	case "F":
		return "Fans"
	case "W":
		return "GPU power"
	case "Y":
		return "NVMe temp"
	case "A":
		return "Disk latency"
	case "Q":
		return "Disk queue"
	case "R":
		return "Net RX"
	case "J":
		return "Net TX"
	case "E":
		return "Net errors"
	case "Z":
		return "Mem pressure"
	case "O":
		return "Failed units"
	case "X":
		return "Reboot needed"
	case "PW":
		return "CPU power"
	case "WR":
		return "NVMe wear"
	}
	if strings.HasPrefix(r.id, "G") && len(r.id) > 1 {
		return "GPU " + r.id[1:]
	}
	if strings.HasPrefix(r.id, "T") && len(r.id) > 1 {
		return "GPU " + r.id[1:] + " temp"
	}
	if strings.HasPrefix(r.id, "F") && len(r.id) > 1 {
		return "Fan " + r.id[1:]
	}
	if r.id == "GF" {
		return "GPU fan"
	}
	return r.id
}

// freezeMatrixGlyphs фиксирует случайные символы один раз на замер.
// Без этого drawGrid перерисовывает старые строки и перегенерирует
// матричные символы на каждом тике — колонки мерцают.
func (u *ui) freezeMatrixGlyphs(rs []reading) {
	if !u.matrix {
		return
	}
	width := 3
	if u.compact {
		width = 1
	}
	used := map[rune]bool{}
	for i := range rs {
		r := &rs[i]
		if r.glyph != "" {
			for _, g := range r.glyph {
				if g != ' ' {
					used[g] = true
				}
			}
			continue
		}
		if r.blank || r.v < 0 {
			continue
		}
		sev := r.severity()
		if r.v == 999 {
			sev = 1
		}
		var s string
		if r.v == 0 {
			z := zeroGlyph()
			if width >= 3 {
				s = " " + string(z) + " "
			} else {
				s = string(z)
			}
		} else if width >= 3 {
			s = string([]rune{
				runeForRow(sev, used),
				runeForRow(sev, used),
				runeForRow(sev, used),
			})
		} else {
			s = string(matrixGlyphFor(sev, used))
		}
		r.glyph = s
		for _, g := range s {
			if g != ' ' {
				used[g] = true
			}
		}
	}
}

// dataRow — строка значений (цифры или квадраты) без служебных символов.
func (u *ui) dataRow(rs []reading) string {
	if u.matrix {
		width := 3
		if u.compact {
			width = 1
		}
		cells := make([]string, len(rs))
		used := map[rune]bool{}
		for j, r := range rs {
			if r.blank || r.v < 0 {
				cells[j] = strings.Repeat(" ", width)
				continue
			}
			s := r.glyph
			if s != "" {
				for _, g := range s {
					if g != ' ' {
						used[g] = true
					}
				}
			} else {
				sev := r.severity()
				if r.v == 999 {
					sev = 1
				}
				if r.v == 0 {
					z := zeroGlyph()
					if width >= 3 {
						s = " " + string(z) + " "
					} else {
						s = string(z)
					}
				} else if width >= 3 {
					// три разных символа уровня из матричного набора
					s = string([]rune{
						runeForRow(sev, used),
						runeForRow(sev, used),
						runeForRow(sev, used),
					})
				} else {
					s = string(matrixGlyphFor(sev, used))
				}
			}
			if u.color {
				s = "\x1b[38;5;46m" + s + reset
			}
			cells[j] = s
		}
		sep := " "
		if u.compact {
			sep = ""
		}
		return strings.Join(cells, sep)
	}
	if u.compact {
		cells := make([]string, len(rs))
		for j, r := range rs {
			if r.blank {
				cells[j] = " "
				continue
			}
			cells[j] = u.compactCell(r)
		}
		return strings.Join(cells, "")
	}
	cells := make([]string, len(rs))
	for j, r := range rs {
		if r.blank {
			cells[j] = "   "
			continue
		}
		switch {
		case u.hybrid && u.color: // цифры на подложке цвета состояния
			cells[j] = u.hybridCell(r)
		case u.blocks && (u.color || u.mono):
			cells[j] = u.blockCell(r)
		default:
			cells[j] = u.digitCell(r)
		}
	}
	return strings.Join(cells, " ")
}

// gradient256 возвращает код цвета 256-цветной палитры для точки шкалы
// 0..1: 0 — зелёный, 0.5 — жёлтый, 1 — красный.
func gradient256(s float64) string {
	r, g, b := rampRGB(s)
	q := func(v int) int { return (v*5 + 128) / 255 } // ближайший куб 6×6×6
	return strconv.Itoa(16 + 36*q(r) + 6*q(g) + q(b))
}

// fgSev/bgSev — цвет значения в обычной или матричной палитре.
func fgSev(sev float64, matrix bool) string {
	if matrix {
		return matrixColor(sev)
	}
	return "\x1b[38;5;" + gradient256(sev) + "m"
}

func bgSev(sev float64, matrix bool) string {
	if matrix {
		return matrixBg(sev)
	}
	return "\x1b[38;5;16;48;5;" + gradient256(sev) + "m"
}

func rampRGB(s float64) (r, g, b int) {
	// зелёный (0,220,0) → жёлтый (255,220,0) → красный (255,40,0)
	switch {
	case s <= 0:
		return 0, 220, 0
	case s >= 1:
		return 255, 40, 0
	}
	t := int(s * 511)
	if t < 256 { // зелёный → жёлтый: красный канал растёт 0..255
		return t, 220, 0
	}
	// жёлтый → красный: зелёный канал падает 220..40
	return 255, 220 - (t-256)*180/255, 0
}

type ui struct {
	w            io.Writer
	tty          bool
	color        bool
	mono         bool
	resizeWindow bool
	threeColumns bool
	rows         int
	cols         int
	gridRows     [][]reading
	gridReady    bool
	baseRS       []reading
	blocks       bool
	hybrid       bool
	compact      bool
	matrix       bool
	rain         bool
	horizontal   bool
	rainLines    []string
	glyphCount   map[string]int
	symbols      bool // показывать «...» вместо 999 (нет ответа)
	lang         string
	head         string
	sep          string
	lastRS       []reading
	pending      []reading // предыдущий замер: печатается на следующем тике
	hasPending   bool
}

func (u *ui) setup() {
	if !u.tty {
		// вне терминала заголовок обычный, сверху
		if u.sep == "" {
			fmt.Fprintf(u.w, "%s\n", u.head)
		} else {
			fmt.Fprintf(u.w, "%s\n%s\n", u.head, u.sep)
		}
		return
	}
	fmt.Fprint(u.w, "\x1b[?25l") // спрятать курсор — не мелькает
	if u.resizeWindow {
		u.drawGrid(u.lastRS)
		return
	}
	if u.rain {
		u.redrawRain(termRows())
		return
	}
	u.redraw(termRows())
}

// warnIfNarrow предупреждает один раз, если терминал уже заголовка:
// строка будет переноситься и таблица поедет.
func (u *ui) warnIfNarrow() {
	if !u.tty {
		return
	}
	if cols := termCols(); cols > 0 && len([]rune(u.head)) > cols {
		fmt.Fprintln(os.Stderr, "lmon: "+lmsg(u.lang, "terminal is narrower than the column set — lines will wrap", "терминал уже набора колонок — строки будут переноситься"))
	}
}

func (u *ui) maybeResize() {
	if u.tty {
		// -1 = размер неизвестен (ошибка ioctl) — не трогаем экран,
		// иначе фейковое «24» вызывало полную перерисовку и мелькание
		if r := termRows(); r > 0 && r != u.rows {
			u.resize(r)
		}
		if u.resizeWindow {
			if c := termCols(); c > 0 && c != u.cols {
				u.drawGrid(u.lastRS)
			}
		}
	}
}

// resize меняет область и перекрашивает заголовок БЕЗ очистки экрана:
// содержимое остаётся, никакой вспышки.
func (u *ui) resize(rows int) {
	if rows < 2 {
		rows = 2
	}
	if u.resizeWindow {
		u.drawGrid(u.lastRS)
		return
	}
	if u.rain {
		u.redrawRain(rows)
		return
	}
	fmt.Fprint(u.w, "\x1b[r") // сброс прежней области прокрутки
	fmt.Fprintf(u.w, "\x1b[1;%dr", rows-1)
	u.paintHeader(rows)
	fmt.Fprintf(u.w, "\x1b[%d;1H", rows-1)
	u.rows = rows
}

// redrawRain: заголовок сверху, новые значения появляются под ним
// и опускаются вниз (старые уходят ниже).
func (u *ui) redrawRain(rows int) {
	if rows < 2 {
		rows = 2
	}
	u.rows = rows
	cols := termCols()
	if cols < 1 {
		cols = 1 << 20
	}
	fmt.Fprint(u.w, "\x1b[2J\x1b[H")
	fmt.Fprintf(u.w, "\x1b[1;1H\x1b[2K%s", clipANSI(u.headerRow(u.lastRS), cols))
	for i, line := range u.rainLines {
		if i >= rows-1 {
			break
		}
		fmt.Fprintf(u.w, "\x1b[%d;1H\x1b[2K%s", i+2, clipANSI(line, cols))
	}
	fmt.Fprintf(u.w, "\x1b[%d;1H\x1b[0J", min(rows, len(u.rainLines)+2))
}

func (u *ui) redraw(rows int) {
	if rows < 2 {
		rows = 2 // минимум: одна строка данных + заголовок
	}
	fmt.Fprint(u.w, "\x1b[2J\x1b[H")
	// прокрутка — всё окно, кроме нижней строки заголовка:
	// заголовок закреплён снизу и виден даже в окне высотой 2 строки
	fmt.Fprintf(u.w, "\x1b[1;%dr", rows-1)
	u.paintHeader(rows)
	fmt.Fprintf(u.w, "\x1b[%d;1H", rows-1)
	u.rows = rows
}

// paintHeader перекрашивает нижний заголовок текущими состояниями колонок.
func (u *ui) paintHeader(rows int) {
	fmt.Fprintf(u.w, "\x1b[%d;1H", rows)
	fmt.Fprint(u.w, u.headerRow(u.lastRS))
}

// headerOf строит строки заголовка и разделителя из списка колонок.
func headerOf(rs []reading) (head, sep string) {
	hs := make([]string, len(rs))
	ss := make([]string, len(rs))
	for i, r := range rs {
		if r.blank {
			hs[i] = "   "
			ss[i] = "   "
			continue
		}
		hs[i] = r.head // головы в реестре уже выровнены до 3 символов
		ss[i] = "---"
	}
	return strings.Join(hs, " "), strings.Join(ss, " ")
}

// headerOfCompact — по одной букве на колонку, без пробелов.
func headerOfCompact(rs []reading) (head, sep string) {
	hs := make([]string, len(rs))
	for i, r := range rs {
		if r.blank {
			hs[i] = " "
			continue
		}
		hs[i] = compactLabel(r)
	}
	return strings.Join(hs, ""), ""
}

// compactLabel — один символ для колонки: буква из id (для пингов/GPU — первая).
func compactLabel(r reading) string {
	id := r.id
	if id == "" {
		id = r.head
	}
	rs := []rune(id)
	if len(rs) == 0 {
		return "?"
	}
	return string(rs[0])
}

// emit выводит строку значений и обновляет цвет нижнего заголовка.
func (u *ui) emit(rs []reading) {
	u.freezeMatrixGlyphs(rs)
	u.lastRS = rs
	if !u.tty {
		fmt.Fprintln(u.w, u.dataRow(rs))
		return
	}
	if u.resizeWindow {
		// Заголовок — текущий замер, строки значений — на один замер позже.
		if u.hasPending {
			u.gridRows = append(u.gridRows, append([]reading(nil), u.pending...))
			if len(u.gridRows) > 200 {
				u.gridRows = u.gridRows[len(u.gridRows)-200:]
			}
		}
		u.pending = rs
		u.hasPending = true
		u.drawGrid(rs)
		return
	}
	if u.rain {
		if !u.hasPending {
			u.pending = rs
			u.hasPending = true
			u.redrawRain(u.rows)
			return
		}
		line := u.dataRow(u.pending)
		u.rainLines = append([]string{line}, u.rainLines...)
		if len(u.rainLines) > u.rows-1 {
			u.rainLines = u.rainLines[:u.rows-1]
		}
		u.pending = rs
		u.redrawRain(u.rows)
		return
	}
	// Заголовок — текущий замер, данные над ним — на один замер позже:
	// цвет сначала появляется в заголовке, затем на следующем тике уходит
	// вверх по истории, без одновременного дубля внизу.
	if !u.hasPending {
		u.pending = rs
		u.hasPending = true
		u.paintHeader(u.rows)
		fmt.Fprintf(u.w, "\x1b[%d;1H", u.rows-1)
		return
	}
	fmt.Fprint(u.w, "\r\n") // прокрутка области данных
	fmt.Fprint(u.w, u.dataRow(u.pending))
	u.pending = rs
	u.paintHeader(u.rows)
	fmt.Fprintf(u.w, "\x1b[%d;1H", u.rows-1)
}

// headerRow — подписи колонок на подложке цвета текущего состояния:
// даже при окне в одну строку данных видно, какая колонка каким цветом.
func (u *ui) headerRow(rs []reading) string {
	if len(rs) == 0 {
		return u.head // до первого измерения — просто подписи
	}
	if u.compact {
		cells := make([]string, len(rs))
		for i, r := range rs {
			if r.blank {
				cells[i] = " "
				continue
			}
			label := compactLabel(r)
			if !u.color {
				cells[i] = label
				continue
			}
			if r.v < 0 {
				if u.matrix {
					cells[i] = bgSev(0, true) + label + reset
				} else {
					cells[i] = purpleBg + label + reset
				}
				continue
			}
			if r.v == 999 {
				if u.matrix {
					cells[i] = bgSev(1, true) + label + reset
				} else {
					cells[i] = redBg + label + reset
				}
				continue
			}
			cells[i] = bgSev(r.severity(), u.matrix) + label + reset
		}
		return strings.Join(cells, "")
	}
	if !u.color {
		cells := make([]string, len(rs))
		for i, r := range rs {
			if r.blank {
				cells[i] = "   "
			} else {
				cells[i] = r.head
			}
		}
		return strings.Join(cells, " ")
	}
	cells := make([]string, len(rs))
	for i, r := range rs {
		if r.blank {
			cells[i] = "   "
			continue
		}
		label := r.head
		if r.v < 0 {
			if u.matrix {
				cells[i] = bgSev(0, true) + label + reset
			} else {
				cells[i] = purpleBg + label + reset
			}
			continue
		}
		if r.v == 999 {
			if u.matrix {
				cells[i] = bgSev(1, true) + label + reset
			} else {
				cells[i] = redBg + label + reset
			}
			continue
		}
		cells[i] = bgSev(r.severity(), u.matrix) + label + reset
	}
	return strings.Join(cells, " ")
}

// restore возвращает нормальный режим терминала (в т.ч. после Ctrl+C).
func (u *ui) restore() {
	if u.tty {
		fmt.Fprint(u.w, "\x1b[r\x1b[?25h\n")
	}
}

// valueText — текст значения фиксированной ширины 3 (без цвета).
func valueText(r reading) string {
	if r.v < 0 { // датчика нет
		return fmt.Sprintf("%3s", "·")
	}
	if r.id == "R" || r.id == "J" { // сеть: КБ/с → K/M/G в трёх клетках
		return rateText(r.v)
	}
	if r.id == "DR" { // диск: MB/s → G/T
		return diskRateText(r.v)
	}
	if r.id == "DI" { // IOPS → K/M/G
		return iopsText(r.v)
	}
	switch {
	case r.v > 999: // слишком большое — индикатор переполнения, ширина сохраняется
		return "+++"
	}
	return fmt.Sprintf("%3d", r.v) // ° живёт в заголовке колонки, не в значениях
}

// rateText — компактный порядок для RX/TX: до 999 — КБ/с,
// дальше M (МБ/с), G (ГБ/с), T (ТБ/с). Ровно три клетки.
func rateText(v int) string {
	if v < 0 {
		return fmt.Sprintf("%3s", "·")
	}
	switch {
	case v < 1000:
		return fmt.Sprintf("%3d", v)
	case v < 10000: // 1..9 MB/s
		return fmt.Sprintf("%2dM", v/1000)
	case v < 100000: // 10..99 MB/s
		return fmt.Sprintf("%2dM", v/1000)
	case v < 1_000_000: // 100..999 MB/s → десятые GB/s
		n := (v + 50_000) / 100_000
		if n >= 10 {
			return " 1G"
		}
		return fmt.Sprintf(".%dG", n)
	case v < 10_000_000: // 1..9 GB/s
		return fmt.Sprintf("%2dG", v/1_000_000)
	case v < 100_000_000: // 10..99 GB/s
		return fmt.Sprintf("%2dG", v/1_000_000)
	case v < 1_000_000_000: // 100..999 GB/s → десятые TB/s
		n := (v + 50_000_000) / 100_000_000
		if n >= 10 {
			return " 1T"
		}
		return fmt.Sprintf(".%dT", n)
	default:
		return "+++"
	}
}

// diskRateText — DR в MB/s; ровно три клетки.
func diskRateText(v int) string {
	if v < 0 {
		return fmt.Sprintf("%3s", "·")
	}
	switch {
	case v < 1000:
		return fmt.Sprintf("%3d", v)
	case v < 100000:
		return fmt.Sprintf("%2dG", v/1000)
	case v < 1_000_000:
		n := (v + 50_000) / 100_000
		if n >= 10 {
			return " 1T"
		}
		return fmt.Sprintf(".%dT", n)
	case v < 10_000_000:
		return fmt.Sprintf("%2dT", v/1_000_000)
	default:
		return "+++"
	}
}

// iopsText — DI в IOPS; ровно три клетки.
func iopsText(v int) string {
	if v < 0 {
		return fmt.Sprintf("%3s", "·")
	}
	switch {
	case v < 1000:
		return fmt.Sprintf("%3d", v)
	case v < 100000:
		return fmt.Sprintf("%2dK", v/1000)
	case v < 1_000_000:
		n := (v + 50_000) / 100_000
		if n >= 10 {
			return " 1M"
		}
		return fmt.Sprintf(".%dM", n)
	case v < 10_000_000:
		return fmt.Sprintf("%2dM", v/1_000_000)
	case v < 100_000_000:
		return fmt.Sprintf("%2dM", v/1_000_000)
	case v < 1_000_000_000:
		n := (v + 50_000_000) / 100_000_000
		if n >= 10 {
			return " 1G"
		}
		return fmt.Sprintf(".%dG", n)
	default:
		return "+++"
	}
}

// displayText — как valueText, но в режиме символов «нет ответа» показывает
// «...» вместо 999 (три точки не путаются с разделителем «---»).
func (u *ui) displayText(r reading) string {
	if u.symbols && r.v == 999 {
		return "..."
	}
	return valueText(r)
}

// digitCell — классическое цифровое представление с трёхступенчатым цветом.
func (u *ui) digitCell(r reading) string {
	if !u.color {
		return u.displayText(r)
	}
	if r.v < 0 {
		return dim + u.displayText(r) + reset
	}
	if u.symbols && r.v == 999 {
		if u.matrix {
			return fgSev(1, true) + "..." + reset
		}
		return red + "..." + reset
	}
	s := u.displayText(r)
	if u.matrix {
		return fgSev(r.severity(), true) + s + reset
	}
	var c string
	if r.invert {
		switch {
		case r.v >= r.green:
			c = grn
		case r.v >= r.yellow:
			c = yel
		default:
			c = red
		}
	} else {
		switch {
		case r.v <= r.green:
			c = grn
		case r.v <= r.yellow:
			c = yel
		default:
			c = red
		}
	}
	return c + s + reset
}

// blockCell — квадрат-индикатор с непррерывной градацией цвета.
// В блочном режиме градусы не приписываются: цвет несёт весь смысл.
func (u *ui) blockCell(r reading) string {
	if u.mono {
		return monoBar(r)
	}
	if r.v < 0 { // датчика нет
		if !u.color {
			return dim + "·" + reset
		}
		if u.matrix {
			return fgSev(0, true) + "███" + reset
		}
		return purple + "███" + reset
	}
	if r.v == 999 { // нет ответа
		if !u.color {
			return red + "..." + reset
		}
		if u.matrix {
			return fgSev(1, true) + "███" + reset
		}
		return redBright + "███" + reset
	}
	return fgSev(r.severity(), u.matrix) + "███" + reset
}

// compactCell — один блок на параметр, без пробелов.
// Цвет — та же градация, что в --bars/--blocks; «·» — нет датчика.
func (u *ui) compactCell(r reading) string {
	if u.mono {
		return monoCompact(r)
	}
	if r.v < 0 {
		if u.color {
			if u.matrix {
				return fgSev(0, true) + "█" + reset
			}
			return purple + "█" + reset
		}
		return "·"
	}
	if r.v == 999 {
		if u.color {
			if u.matrix {
				return fgSev(1, true) + "█" + reset
			}
			return redBright + "█" + reset
		}
		return "!"
	}
	if !u.color {
		return "█"
	}
	return fgSev(r.severity(), u.matrix) + "█" + reset
}

// monoBar — монохромная шкала заполнения для --bars/--blocks.
func monoBar(r reading) string {
	if r.blank {
		return "   "
	}
	if r.v < 0 {
		return "???"
	}
	if r.v == 999 {
		return "!!!"
	}
	n := int(r.severity()*6 + 0.5)
	if n < 0 {
		n = 0
	}
	if n > 6 {
		n = 6
	}
	return []string{" . ", "░  ", "░▒ ", "░▒▓", "▒▓█", "▓██", "███"}[n]
}

// monoCompact — один монохромный символ на параметр.
func monoCompact(r reading) string {
	if r.v < 0 {
		return "?"
	}
	if r.v == 999 {
		return "!"
	}
	n := int(r.severity()*4 + 0.5)
	if n < 0 {
		n = 0
	}
	if n > 4 {
		n = 4
	}
	return string([]rune{'·', '░', '▒', '▓', '█'}[n])
}

// hybridCell — смешанный режим: точные цифры на подложке цвета состояния
// (как нижняя лента заголовка, но в потоке данных).
func (u *ui) hybridCell(r reading) string {
	if r.v < 0 {
		return dim + u.displayText(r) + reset
	}
	return bgSev(r.severity(), u.matrix) + u.displayText(r) + reset
}

func stdoutIsTTY() bool {
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// splitColsSpec режет --cols по запятым, сохраняя пустые сегменты как "_".
// Пустые сегменты по краям отбрасываются: "пусто" имеет смысл только между
// индикаторами (NG,,M — один пустой столбик).
func splitColsSpec(spec string) []string {
	var out []string
	raw := strings.Split(spec, ",")
	for i, seg := range raw {
		if strings.TrimSpace(seg) == "" {
			if i > 0 && i < len(raw)-1 {
				out = append(out, "_")
			}
			continue
		}
		for _, tok := range strings.FieldsFunc(seg, func(r rune) bool {
			return r == ' ' || r == '+' || r == '\t'
		}) {
			out = append(out, tok)
		}
	}
	// NG,,,M → два пустых; NG,, → хвостовые пустые не нужны
	for len(out) > 0 && out[0] == "_" {
		out = out[1:]
	}
	for len(out) > 0 && out[len(out)-1] == "_" {
		out = out[:len(out)-1]
	}
	return out
}

// parseGPUIdx разбирает --gpu-index: «1» или «0,1». Пустой список → [0].
func parseGPUIdx(spec, lang string) ([]int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return []int{0}, nil
	}
	seen := map[int]bool{}
	var out []int
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return nil, fmt.Errorf(lmsg(lang,
				"--gpu-index: expected a non-negative number, got %q",
				"--gpu-index: ожидается неотрицательное число, получено %q"), part)
		}
		if seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil, errors.New(lmsg(lang, "--gpu-index: empty GPU list", "--gpu-index: пустой список GPU"))
	}
	return out, nil
}
