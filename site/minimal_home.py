"""Minimal homepage blocks for lmon.martiyanov.com."""

SCREENSHOT = "/assets/img/screenshot-hybrid.png"
RELEASES = "https://github.com/martiyanov/lmon/releases/tag/v1.57.4"
LMON = "https://github.com/martiyanov/lmon"
TMUX = "https://github.com/martiyanov/lmon-tmux"
OMARCHY = "https://plugins.omarchy.org/plugin.html?id=io.github.martiyanov.lmon"
MACOS = "https://github.com/martiyanov/lmon-mac"
WINDOWS = "https://github.com/martiyanov/lmon-windows"


def hero(lang):
    if lang == "ru":
        return '''<main id="main">
<section class="hero">
  <div class="wrap hero-grid">
    <div class="hero-copy">
      <p class="eyebrow">lmon 1.57.4</p>
      <h1>Показатели компьютера<br>в одной строке</h1>
      <p class="hero-lede">Сеть, процессор, память, температура и диск — в терминале, строке меню macOS или на панели задач Windows. Бесплатно. Исходный код открыт.</p>
      <div class="hero-actions"><a class="button button--solid" href="https://github.com/martiyanov/lmon/releases/tag/v1.57.4">Скачать</a><a class="button" href="#install">Установка</a></div>
      <ul class="hero-meta"><li>macOS</li><li>Linux</li><li>Windows</li><li>MIT</li></ul>
    </div>
    <div class="hero-visual">
      <figure class="shot">
        <img src="/assets/img/screenshot-hybrid.png" width="404" height="274" alt="Окно терминала lmon --hybrid: цветные столбцы сети, нагрузки, памяти и температуры">
        <figcaption><span>lmon в терминале</span><span>режим --hybrid</span></figcaption>
      </figure>
    </div>
  </div>
</section>
'''
    return '''<main id="main">
<section class="hero">
  <div class="wrap hero-grid">
    <div class="hero-copy">
      <p class="eyebrow">lmon 1.57.4</p>
      <h1>Computer metrics<br>in one line</h1>
      <p class="hero-lede">Network, CPU, memory, temperature and disk — in your terminal, macOS menu bar or Windows taskbar. Free and open source.</p>
      <div class="hero-actions"><a class="button button--solid" href="https://github.com/martiyanov/lmon/releases/tag/v1.57.4">Download</a><a class="button" href="#install">Install</a></div>
      <ul class="hero-meta"><li>macOS</li><li>Linux</li><li>Windows</li><li>MIT</li></ul>
    </div>
    <div class="hero-visual">
      <figure class="shot">
        <img src="/assets/img/screenshot-hybrid.png" width="404" height="274" alt="lmon --hybrid terminal window: coloured network, load, memory and temperature columns">
        <figcaption><span>lmon in a terminal</span><span>mode --hybrid</span></figcaption>
      </figure>
    </div>
  </div>
</section>
'''


def modes_section(lang, data):
    tabs = "".join(
        f'<button class="mode-tab" type="button" role="tab" id="tab-{m}" aria-controls="panel-{m}" aria-selected="{"true" if i == 0 else "false"}" data-mode="{m}">{flag}<small>{desc}</small></button>'
        for i, (m, flag, desc, img, alt) in enumerate(data)
    )
    panels = "".join(
        f'<figure class="mode-panel{" is-active" if i == 0 else ""}" role="tabpanel" id="panel-{m}" aria-labelledby="tab-{m}" data-panel="{m}"><img src="/assets/img/{img}" width="404" height="274" alt="{alt}" loading="{"eager" if i == 0 else "lazy"}"><figcaption><b>{flag}</b><span>{desc}</span></figcaption></figure>'
        for i, (m, flag, desc, img, alt) in enumerate(data)
    )
    if lang == "ru":
        return f'''<section class="section" id="modes">
  <div class="wrap">
    <div class="section-head">
      <h2 class="section-title">Виды вывода</h2>
      <p class="section-lede">Режим выбирается при запуске. Показатели и их порядок при этом не меняются.</p>
    </div>
    <div class="modes-layout">
      <div class="mode-tabs" role="tablist" aria-label="Режимы вывода lmon">{tabs}</div>
      <div class="mode-stage"><div class="mode-panels">{panels}</div><div class="mode-autoplay-row"><button class="mode-autoplay" type="button" data-mode-autoplay data-label-pause="Пауза" data-label-play="Включить автопоказ" aria-pressed="false">Пауза</button><span class="mode-autoplay-hint">Скриншоты сменяются автоматически. Наведите на них курсор, чтобы остановить смену.</span></div><p class="mode-note">Все параметры — в <code>lmon --help</code>.</p></div>
    </div>
  </div>
</section>'''
    return f'''<section class="section" id="modes">
  <div class="wrap">
    <div class="section-head">
      <h2 class="section-title">Output modes</h2>
      <p class="section-lede">The mode is chosen at launch. The metrics and their order stay the same.</p>
    </div>
    <div class="modes-layout">
      <div class="mode-tabs" role="tablist" aria-label="lmon output modes">{tabs}</div>
      <div class="mode-stage"><div class="mode-panels">{panels}</div><div class="mode-autoplay-row"><button class="mode-autoplay" type="button" data-mode-autoplay data-label-pause="Pause" data-label-play="Start slideshow" aria-pressed="false">Pause</button><span class="mode-autoplay-hint">Screenshots change automatically. Hover over them to pause.</span></div><p class="mode-note">All options are in <code>lmon --help</code>.</p></div>
    </div>
  </div>
</section>'''


def metrics_section(lang):
    if lang == "ru":
        rows = [
            ("NET", "Задержка до 8.8.8.8, мс"),
            ("GTW", "Задержка до шлюза, мс"),
            ("CPU", "Загрузка процессора, %"),
            ("RUN", "Сколько задач в среднем ждут процессор"),
            ("MEM", "Занятая память, %"),
            ("C°", "Температура процессора, °C"),
            ("DSK", "Занятость диска, %"),
            ("SWP", "Занятость файла подкачки, %"),
        ]
        title, lede = "Что показывает", "Набор и порядок колонок можно менять."
        note = "Зелёный — в норме. Жёлтый — стоит проверить. Красный — выше порога. Точка вместо числа — показатель недоступен. Три точки — нет ответа."
        aria = "Показатели lmon"
    else:
        rows = [
            ("NET", "Latency to 8.8.8.8, ms"),
            ("GTW", "Latency to the gateway, ms"),
            ("CPU", "CPU load, %"),
            ("RUN", "Tasks waiting for the CPU on average"),
            ("MEM", "Memory used, %"),
            ("C°", "CPU temperature, °C"),
            ("DSK", "Disk used, %"),
            ("SWP", "Swap used, %"),
        ]
        title, lede = "Metrics", "You can choose and reorder the columns."
        note = "Green — fine. Yellow — worth checking. Red — above the threshold. A dot means the metric is unavailable; three dots mean no reply."
        aria = "lmon metrics"
    row_html = "".join(f'<div class="metric-row"><dt>{code}</dt><dd>{text}</dd></div>' for code, text in rows)
    return f'''<section class="section" id="metrics">
  <div class="wrap">
    <div class="section-head"><h2 class="section-title">{title}</h2><p class="section-lede">{lede}</p></div>
    <dl class="metric-grid" aria-label="{aria}">{row_html}</dl>
    <p class="metric-note">{note}</p>
  </div>
</section>'''


def apps_section(lang):
    if lang == "ru":
        return '''<section class="section" id="apps">
  <div class="wrap">
    <div class="section-head"><h2 class="section-title">Приложения</h2><p class="section-lede">Помимо терминальной версии, есть приложения lmon для macOS и Windows.</p></div>
    <div class="apps-grid">
      <article class="app-card" id="macos">
        <h3>macOS</h3>
        <p>Показатели в строке меню. Наведите курсор — увидите значения. Нажмите — откроются окно lmon и настройки.</p>
        <p class="app-meta">0.1.0 · macOS 14+ · Apple Silicon и Intel</p>
        <p class="app-note">Версия для Mac App Store сейчас проходит проверку Apple. Температура процессора в ней недоступна: macOS ограничивает доступ к датчику.</p>
        <p class="app-actions"><a href="https://github.com/martiyanov/lmon-mac/releases/tag/v0.1.0">Скачать</a><a href="https://github.com/martiyanov/lmon-mac">Инструкция</a></p>
      </article>
      <article class="app-card" id="windows">
        <h3>Windows</h3>
        <p>Windows 11: шкалы в панели задач рядом с погодой. Windows 10: те же шкалы в области уведомлений. Наведите курсор — увидите значения. Нажмите, чтобы открыть окно lmon, перейти к настройкам или запустить терминальную версию.</p>
        <p class="app-meta">0.1.0 · Windows 10 и 11</p>
        <p class="app-note">Сборка не подписана — Windows может показать предупреждение. После обновления Windows виджет в панели задач может перестать работать.</p>
        <p class="app-actions"><a href="https://github.com/martiyanov/lmon-windows/releases/tag/v0.1.0">Скачать</a><a href="https://github.com/martiyanov/lmon-windows">Инструкция</a></p>
      </article>
    </div>
    <p class="also">Ещё: <a href="https://github.com/martiyanov/lmon-tmux">tmux</a> — окно открывается сочетанием <code>prefix + l</code>; <a href="https://plugins.omarchy.org/plugin.html?id=io.github.martiyanov.lmon">Omarchy</a> — виджет в строке состояния.</p>
  </div>
</section>'''
    return '''<section class="section" id="apps">
  <div class="wrap">
    <div class="section-head"><h2 class="section-title">Apps</h2><p class="section-lede">There are also lmon apps for macOS and Windows.</p></div>
    <div class="apps-grid">
      <article class="app-card" id="macos">
        <h3>macOS</h3>
        <p>Gauges in the menu bar. Hover for a tooltip; click for the lmon window and settings.</p>
        <p class="app-meta">0.1.0 · macOS 14+ · Apple Silicon and Intel</p>
        <p class="app-note">The Mac App Store version is currently in review. CPU temperature is unavailable there: macOS does not allow a sandboxed app to read the sensor.</p>
        <p class="app-actions"><a href="https://github.com/martiyanov/lmon-mac/releases/tag/v0.1.0">Download</a><a href="https://github.com/martiyanov/lmon-mac">Instructions</a></p>
      </article>
      <article class="app-card" id="windows">
        <h3>Windows</h3>
        <p>Windows 11: gauges in the taskbar next to the weather. Windows 10: the same gauges in the notification area. Hover for the values; click for the lmon window, settings and launching the terminal.</p>
        <p class="app-meta">0.1.0 · Windows 10 and 11</p>
        <p class="app-note">The build is unsigned, so Windows may show a warning. The Windows 11 taskbar widget is an early version and may stop working after a Windows update.</p>
        <p class="app-actions"><a href="https://github.com/martiyanov/lmon-windows/releases/tag/v0.1.0">Download</a><a href="https://github.com/martiyanov/lmon-windows">Instructions</a></p>
      </article>
    </div>
    <p class="also">Also: <a href="https://github.com/martiyanov/lmon-tmux">tmux</a> — a popup opens with <code>prefix + l</code>; <a href="https://plugins.omarchy.org/plugin.html?id=io.github.martiyanov.lmon">Omarchy</a> — a status-bar widget.</p>
  </div>
</section>'''


INSTALL_RU = r'''<section class="section" id="install">
  <div class="wrap">
    <div class="section-head"><h2 class="section-title">Установка</h2><p class="section-lede">Выберите систему. Другие способы, ARM-сборки и Ubuntu PPA — в <a href="https://github.com/martiyanov/lmon/blob/main/README.ru.md">README</a>.</p></div>
    <div class="install-grid">
      <article class="install-card"><div class="install-top"><h3>macOS</h3><span class="via">Homebrew</span></div><pre><code id="cmd-macos">brew install martiyanov/tap/lmon</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-macos" data-copied="Скопировано">Копировать</button><small>Intel и Apple Silicon</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Linux</h3><span class="via">Debian и Ubuntu</span></div><pre><code id="cmd-deb">curl -fsSLO https://github.com/martiyanov/lmon/releases/latest/download/lmon_amd64.deb
sudo dpkg -i lmon_amd64.deb</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-deb" data-copied="Скопировано">Копировать</button><small>Пакет .deb для amd64</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Fedora</h3><span class="via">COPR · 44/45</span></div><pre><code id="cmd-fedora">sudo dnf copr enable stef2k/lmon
sudo dnf install lmon</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-fedora" data-copied="Скопировано">Копировать</button><small>x86_64 и aarch64</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Windows 10/11</h3><span class="via">PowerShell</span></div><details><summary class="copy">Показать скрипт</summary><pre><code id="cmd-win">$arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
$tmp = Join-Path $env:TEMP "lmon-update"
Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
New-Item -ItemType Directory $tmp | Out-Null
curl.exe -fsSL -o "$tmp\lmon.zip" "https://github.com/martiyanov/lmon/releases/latest/download/lmon_windows_$arch.zip"
Expand-Archive -Path "$tmp\lmon.zip" -DestinationPath $tmp -Force
Move-Item -Force "$tmp\lmon.exe" "$env:LOCALAPPDATA\Microsoft\WindowsApps\lmon.exe"
lmon --version</code></pre></details><div class="install-foot"><small>Цвета лучше видны в Windows Terminal</small></div></article>
    </div>
    <p class="install-more">Дополнительно: <a href="https://github.com/martiyanov/lmon-tmux">tmux-плагин</a> и <a href="https://plugins.omarchy.org/plugin.html?id=io.github.martiyanov.lmon">виджет для Omarchy</a>. </p>
  </div>
</section>'''

INSTALL_EN = r'''<section class="section" id="install">
  <div class="wrap">
    <div class="section-head"><h2 class="section-title">Install</h2><p class="section-lede">Choose your system. Other options, ARM builds and the Ubuntu PPA are in the <a href="https://github.com/martiyanov/lmon/blob/main/README.md">README</a>.</p></div>
    <div class="install-grid">
      <article class="install-card"><div class="install-top"><h3>macOS</h3><span class="via">Homebrew</span></div><pre><code id="cmd-macos">brew install martiyanov/tap/lmon</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-macos" data-copied="Copied">Copy</button><small>Intel and Apple Silicon</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Linux</h3><span class="via">Debian and Ubuntu</span></div><pre><code id="cmd-deb">curl -fsSLO https://github.com/martiyanov/lmon/releases/latest/download/lmon_amd64.deb
sudo dpkg -i lmon_amd64.deb</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-deb" data-copied="Copied">Copy</button><small>.deb package for amd64</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Fedora</h3><span class="via">COPR · 44/45</span></div><pre><code id="cmd-fedora">sudo dnf copr enable stef2k/lmon
sudo dnf install lmon</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-fedora" data-copied="Copied">Copy</button><small>x86_64 and aarch64</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Windows 10/11</h3><span class="via">PowerShell</span></div><details><summary class="copy">Show script</summary><pre><code id="cmd-win">$arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
$tmp = Join-Path $env:TEMP "lmon-update"
Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
New-Item -ItemType Directory $tmp | Out-Null
curl.exe -fsSL -o "$tmp\lmon.zip" "https://github.com/martiyanov/lmon/releases/latest/download/lmon_windows_$arch.zip"
Expand-Archive -Path "$tmp\lmon.zip" -DestinationPath $tmp -Force
Move-Item -Force "$tmp\lmon.exe" "$env:LOCALAPPDATA\Microsoft\WindowsApps\lmon.exe"
lmon --version</code></pre></details><div class="install-foot"><small>Colours are easier to see in Windows Terminal</small></div></article>
    </div>
    <p class="install-more">Also: the <a href="https://github.com/martiyanov/lmon-tmux">tmux plugin</a> and the <a href="https://plugins.omarchy.org/plugin.html?id=io.github.martiyanov.lmon">Omarchy widget</a>. </p>
  </div>
</section>'''


def install_section(lang):
    return INSTALL_RU if lang == "ru" else INSTALL_EN
