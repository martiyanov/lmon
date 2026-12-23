"""Build the lmon site (RU + EN). Run: python3 build.py"""
from pathlib import Path
import json

ROOT = Path(__file__).resolve().parent
DOMAIN = "https://lmon.martiyanov.com"
ADDR = "UQBK5vbqkwy_DPyRUkKeNhTxgf7wzl4Bp2k0BHIntrowGBVi"
METRIKA = '''<!-- Yandex.Metrika counter -->
<script type="text/javascript">
    (function(m,e,t,r,i,k,a){
        m[i]=m[i]||function(){(m[i].a=m[i].a||[]).push(arguments)};
        m[i].l=1*new Date();
        for (var j = 0; j < document.scripts.length; j++) {if (document.scripts[j].src === r) { return; }}
        k=e.createElement(t),a=e.getElementsByTagName(t)[0],k.async=1,k.src=r,a.parentNode.insertBefore(k,a)
    })(window, document,'script','https://mc.yandex.ru/metrika/tag.js?id=115391691', 'ym');
    ym(115391691, 'init', {ssr:true, clickmap:true, ecommerce:"dataLayer", referrer: document.referrer, url: location.href, accurateTrackBounce:true, trackLinks:true});
</script>
<noscript><div><img src="https://mc.yandex.ru/watch/115391691" style="position:absolute; left:-9999px;" alt="" /></div></noscript>
<!-- /Yandex.Metrika counter -->'''


def head(lang, title, desc, path, graph_desc, page_type="website"):
    lang2 = "en" if lang == "en" else "ru"
    ru_path = "/" if path in ("/", "/en/") else ("/donate/" if path in ("/donate/", "/en/donate/") else path)
    en_path = "/en/" if path in ("/", "/en/") else ("/en/donate/" if path in ("/donate/", "/en/donate/") else path)
    canonical = DOMAIN + path
    website = {"@type": "WebSite", "@id": DOMAIN + "/#website", "url": DOMAIN + "/", "name": "lmon", "alternateName": "lmon — показатели компьютера", "inLanguage": ["ru", "en"]}
    if 'Application' in title:
        pass
    if graph_desc:
        ld = {"@context": "https://schema.org", "@graph": [website, {"@type": "SoftwareApplication", "@id": DOMAIN + "/#software", "name": "lmon", "applicationCategory": "DeveloperApplication", "applicationSubCategory": "System monitoring", "operatingSystem": "macOS, Linux, Windows", "softwareVersion": "1.57.3", "description": graph_desc, "url": DOMAIN + "/", "downloadUrl": "https://github.com/martiyanov/lmon/releases/latest", "codeRepository": "https://github.com/martiyanov/lmon", "screenshot": [DOMAIN + "/assets/img/screenshot-digits.png", DOMAIN + "/assets/img/screenshot-hybrid.png"], "license": "https://opensource.org/license/mit", "isAccessibleForFree": True, "offers": {"@type": "Offer", "price": "0", "priceCurrency": "USD"}, "author": {"@type": "Person", "name": "martiyanov", "url": "https://github.com/martiyanov"}, "sameAs": ["https://github.com/martiyanov/omarchy-lmon", "https://github.com/martiyanov/lmon-mac", "https://github.com/martiyanov/lmon-windows", "https://plugins.omarchy.org/plugin.html?id=io.github.martiyanov.lmon"]}]}
        ldblock = '<script type="application/ld+json">\n' + json.dumps(ld, ensure_ascii=False, indent=2) + '\n</script>\n'
    else:
        ldblock = ''
    return f'''<!DOCTYPE html>
<html lang="{lang2}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{title}</title>
<meta name="description" content="{desc}">
<link rel="canonical" href="{canonical}">
<link rel="alternate" hreflang="ru" href="{DOMAIN + ru_path}">
<link rel="alternate" hreflang="en" href="{DOMAIN + en_path}">
<link rel="alternate" hreflang="x-default" href="{DOMAIN + en_path}">
<meta name="robots" content="index,follow,max-image-preview:large">
<meta name="author" content="martiyanov">
<meta name="theme-color" content="#f1eee4">
<meta property="og:type" content="{page_type}">
<meta property="og:site_name" content="lmon">
<meta property="og:locale" content="{'ru_RU' if lang2 == 'ru' else 'en_US'}">
<meta property="og:locale:alternate" content="{'en_US' if lang2 == 'ru' else 'ru_RU'}">
<meta property="og:url" content="{canonical}">
<meta property="og:title" content="{title}">
<meta property="og:description" content="{desc}">
<meta property="og:image" content="{DOMAIN}/assets/img/og.png">
<meta property="og:image:alt" content="{'lmon — показатели компьютера' if lang2 == 'ru' else 'lmon — system monitor'}">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:title" content="{title}">
<meta name="twitter:description" content="{desc}">
<meta name="twitter:image" content="{DOMAIN}/assets/img/og.png">
<meta name="google-site-verification" content="CVZHTLVwa7RO7exBkYoDkDrB0W9i4xlwwCCE9oTEMdk" />
<meta name="msvalidate.01" content="8B7FB3EC596461F8845664FC7CC901B8" />
<link rel="icon" href="/favicon.svg" type="image/svg+xml">
<link rel="stylesheet" href="/assets/site.css">
<script>document.documentElement.classList.add('js')</script>
{ldblock}{METRIKA}
</head>
<body>
<a class="skip-link" href="#main">{'К содержанию' if lang2 == 'ru' else 'Skip to content'}</a>
'''


def header(lang):
    ru = lang == "ru"
    home = "/" if ru else "/en/"
    pre = "" if ru else "/"
    tr = {
        "ru": dict(nav=[("why", "Зачем"), ("modes", "Виды"), ("surfaces", "Где работает"), ("macos", "macOS"), ("windows", "Windows"), ("install", "Установка")], gh="GitHub ↗", lang="EN", langhref="/en/", langcode="en", support="Поддержать", supporthref="/donate/"),
        "en": dict(nav=[("why", "Why"), ("modes", "Modes"), ("surfaces", "Surfaces"), ("macos", "macOS"), ("windows", "Windows"), ("install", "Install")], gh="GitHub ↗", lang="RU", langhref="/", langcode="ru", support="Support", supporthref="/en/donate/"),
    }[lang]
    nav = "".join(f'<a href="{pre}#{k}">{v}</a>' for k, v in tr["nav"])
    return f'''<header class="site-header">
  <div class="wrap header-inner">
    <a class="brand" href="{home}"><img src="/favicon.svg" width="30" height="30" alt="">lmon</a>
    <nav class="site-nav" aria-label="{'Разделы' if ru else 'Sections'}">{nav}</nav>
    <div class="header-actions">
      <a class="gh" href="https://github.com/martiyanov/lmon">{tr['gh']}</a>
      <a class="lang" href="{tr['langhref']}" lang="{tr['langcode']}">{tr['lang']}</a>
      <a class="button button--solid button--small" href="{tr['supporthref']}">{tr['support']}</a>
    </div>
  </div>
</header>
'''


def tape(lang='ru'):
    if lang == 'en':
        unit = 'COLOUR → SHAPE → DIGITS <span>·</span> YOUR METRICS <span>·</span> YOUR ORDER <span>·</span> MANY INDICATORS <span>·</span> ONE GLANCE <span>·</span> MIT <span>·</span> '
    else:
        unit = 'ЦВЕТ → ФОРМА → ЦИФРЫ <span>·</span> СВОИ ПОКАЗАТЕЛИ <span>·</span> СВОЙ ПОРЯДОК <span>·</span> ОДИН ВЗГЛЯД <span>·</span> MIT <span>·</span> '
    return '<div class="tape" aria-hidden="true"><div class="tape-track"><div class="tape-line">' + unit + '</div><div class="tape-line">' + unit + '</div></div></div>\n'


def footer(lang):
    if lang == "ru":
        return '''<footer class="site-footer"><div class="wrap">
  <div class="footer-grid">
    <div><a class="footer-brand" href="/"><img src="/favicon.svg" width="28" height="28" alt="">lmon</a><p class="footer-tag">Один взгляд — и всё понятно. Бесплатно, с открытым кодом, без сбора статистики.</p></div>
    <div><h2 class="footer-head">Разделы</h2><ul class="footer-links"><li><a href="#modes">Виды</a></li><li><a href="#surfaces">Где работает</a></li><li><a href="#macos">macOS</a></li><li><a href="#windows">Windows</a></li><li><a href="#install">Установка</a></li></ul></div>
    <div><h2 class="footer-head">Код</h2><ul class="footer-links"><li><a href="https://github.com/martiyanov/lmon">GitHub</a></li><li><a href="https://github.com/martiyanov/lmon/releases">Релизы</a></li><li><a href="https://github.com/martiyanov/lmon/blob/main/README.ru.md">README</a></li></ul></div>
    <div><h2 class="footer-head">Другое</h2><ul class="footer-links"><li><a href="/donate/">Поддержать lmon</a></li><li><a href="/privacy/">Конфиденциальность</a></li><li><a href="https://github.com/martiyanov/lmon-tmux">Плагин для tmux</a></li><li><a href="/en/" lang="en">English</a></li></ul></div>
  </div>
  <div class="footer-bottom"><span>© 2026 martiyanov · MIT</span><span>macOS · Linux · Windows</span></div>
</div></footer>'''
    return '''<footer class="site-footer"><div class="wrap">
  <div class="footer-grid">
    <div><a class="footer-brand" href="/en/"><img src="/favicon.svg" width="28" height="28" alt="">lmon</a><p class="footer-tag">See what’s happening at a glance. Free, open, telemetry-free.</p></div>
    <div><h2 class="footer-head">Product</h2><ul class="footer-links"><li><a href="#modes">Modes</a></li><li><a href="#surfaces">Surfaces</a></li><li><a href="#macos">macOS</a></li><li><a href="#windows">Windows</a></li><li><a href="#install">Install</a></li></ul></div>
    <div><h2 class="footer-head">Code</h2><ul class="footer-links"><li><a href="https://github.com/martiyanov/lmon">GitHub</a></li><li><a href="https://github.com/martiyanov/lmon/releases">Releases</a></li><li><a href="https://github.com/martiyanov/lmon/blob/main/README.md">README</a></li></ul></div>
    <div><h2 class="footer-head">More</h2><ul class="footer-links"><li><a href="/en/donate/">Support lmon</a></li><li><a href="/en/privacy/">Privacy</a></li><li><a href="https://github.com/martiyanov/lmon-tmux">tmux plugin</a></li><li><a href="/" lang="ru">Русский</a></li></ul></div>
  </div>
  <div class="footer-bottom"><span>© 2026 martiyanov · MIT</span><span>macOS · Linux · Windows</span></div>
</div></footer>'''


MODES = {
    "ru": [
        ("digits", "lmon", "Цифры и цвет состояния", "screenshot-digits.png", "lmon: цифры и цвет состояния"),
        ("bars", "lmon --bars", "Только цвет, без цифр", "screenshot-blocks.png", "lmon --bars: цветные блоки без цифр"),
        ("hybrid", "lmon --hybrid", "Цифры на цветном фоне", "screenshot-hybrid.png", "lmon --hybrid: цифры на цветном фоне"),
        ("compact", "lmon --compact", "Минимум места", "screenshot-compact.png", "lmon --compact: компактные цветные ячейки"),
        ("matrix", "lmon --matrix", "Катакана, цифры и латиница", "screenshot-matrix.png", "lmon --matrix: матричный вывод"),
        ("rain", "lmon --rain --matrix", "Знаки падают вниз", "screenshot-rain.png", "lmon --rain --matrix: падающая матрица"),
    ],
    "en": [
        ("digits", "lmon", "Digits and state colour", "screenshot-digits.png", "lmon: digits and state colour"),
        ("bars", "lmon --bars", "Colour only, no numbers", "screenshot-blocks.png", "lmon --bars: colour blocks, no digits"),
        ("hybrid", "lmon --hybrid", "Numbers on a state-coloured background", "screenshot-hybrid.png", "lmon --hybrid: digits on a coloured background"),
        ("compact", "lmon --compact", "Minimum space", "screenshot-compact.png", "lmon --compact: compact coloured cells"),
        ("matrix", "lmon --matrix", "Katakana, digits, Latin", "screenshot-matrix.png", "lmon --matrix: matrix output"),
        ("rain", "lmon --rain --matrix", "The matrix falls down", "screenshot-rain.png", "lmon --rain --matrix: falling matrix"),
    ],
}

def modes_section(lang):
    data = MODES[lang]
    tabs = "".join(
        f'<button class="mode-tab" type="button" role="tab" id="tab-{m}" aria-controls="panel-{m}" aria-selected="{"true" if i==0 else "false"}" data-mode="{m}"><span>{flag}<small>{desc}</small></span></button>'
        for i, (m, flag, desc, img, alt) in enumerate(data)
    )
    panels = "".join(
        f'<figure class="mode-panel{" is-active" if i==0 else ""}" role="tabpanel" id="panel-{m}" aria-labelledby="tab-{m}" data-panel="{m}"><img src="/assets/img/{img}" width="309" height="310" alt="{alt}" loading="{"eager" if i==0 else "lazy"}"><figcaption><b>{flag}</b><span>{desc}</span></figcaption></figure>'
        for i, (m, flag, desc, img, alt) in enumerate(data)
    )
    if lang == "ru":
        return f'''<section class="section" id="modes">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">02 / виды</span>
      <div><h2 class="section-title">Одна программа —<br><em>шесть видов.</em></h2><p class="section-lede">По умолчанию lmon показывает цифры. Можно оставить только цвет, убрать подписи, включить компактный вид или матрицу. Показатели при этом не меняются.</p></div>
    </div>
    <div class="modes-layout">
      <div class="mode-tabs" role="tablist" aria-label="Режимы вывода lmon">{tabs}</div>
      <div class="mode-stage"><div class="mode-panels">{panels}</div><div class="mode-autoplay-row"><button class="mode-autoplay" type="button" data-mode-autoplay data-label-pause="Пауза" data-label-play="Включить автопоказ" aria-pressed="false">Пауза</button><span class="mode-autoplay-hint">Кадры меняются сами. Наведите курсор, чтобы остановить.</span></div><p class="mode-note">Все виды включаются параметром запуска. Полный список — в <code>lmon --help</code>. На скриншотах — настоящий вывод lmon.</p></div>
    </div>
  </div>
</section>'''
    return f'''<section class="section" id="modes">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">02 / modes</span>
      <div><h2 class="section-title">One pulse —<br><em>six moods.</em></h2><p class="section-lede">lmon can speak in digits, colour, compact cells or a matrix. Pick a flag; the core stays the same.</p></div>
    </div>
    <div class="modes-layout">
      <div class="mode-tabs" role="tablist" aria-label="lmon output modes">{tabs}</div>
      <div class="mode-stage"><div class="mode-panels">{panels}</div><div class="mode-autoplay-row"><button class="mode-autoplay" type="button" data-mode-autoplay data-label-pause="Pause" data-label-play="Start slideshow" aria-pressed="false">Pause</button><span class="mode-autoplay-hint">Screenshots change by themselves. Hover to hold.</span></div><p class="mode-note">Every mode ships in the same binary. Run <code>lmon --help</code> for the rest. The screenshots show real lmon output.</p></div>
    </div>
  </div>
</section>'''


def numbers(lang):
    if lang == "ru":
        return '''<dl class="numbers" aria-label="lmon в четырёх числах">
  <div class="number"><dt>1</dt><dd>строка на весь статус</dd></div>
  <div class="number"><dt>1 с</dt><dd>между обновлениями</dd></div>
  <div class="number"><dt>≈1 МБ</dt><dd>один файл без зависимостей</dd></div>
  <div class="number"><dt>0</dt><dd>фоновых служб и сбора статистики</dd></div>
</dl>'''
    return '''<dl class="numbers" aria-label="lmon in four numbers">
  <div class="number"><dt>1</dt><dd>line — the whole status</dd></div>
  <div class="number"><dt>1 Hz</dt><dd>poll frequency</dd></div>
  <div class="number"><dt>~1 MB</dt><dd>static binary</dd></div>
  <div class="number"><dt>0</dt><dd>daemons, history, telemetry</dd></div>
</dl>'''


def why_section(lang):
    if lang == "ru":
        return f'''<section class="section" id="why">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">01 / зачем</span>
      <div><h2 class="section-title">Без графиков —<br><em>сразу видно.</em></h2><p class="section-lede">lmon показывает состояние компьютера в одной строке. Цвет сразу говорит, всё ли в порядке. Цифры можно посмотреть, если понадобятся.</p></div>
    </div>
    {numbers(lang)}
    <div class="dark-panel">
      <p class="eyebrow">как это устроено</p>
      <div class="principles" style="margin-top:24px">
        <article class="principle"><span class="n">01 / простота</span><h3>Один файл.</h3><p>Около 1 МБ, без зависимостей, фоновых служб и базы данных. lmon — небольшая утилита, а не система мониторинга.</p></article>
        <article class="principle"><span class="n">02 / цвет</span><h3>Цвет вместо цифр.</h3><p>Зелёный — всё в порядке, жёлтый — стоит присмотреться, красный — пора разбираться. Цифры есть в подсказке при наведении.</p></article>
        <article class="principle"><span class="n">03 / честность</span><h3>Не измерено — не показано.</h3><p>Если датчика нет, вместо числа будет точка. Если система не умеет такое измерять, столбец просто скрывается.</p></article>
      </div>
      <div class="manifesto">
        <blockquote>«Запустил в углу экрана — и <em>боковым зрением</em> видишь, всё ли в порядке».</blockquote>
        <div class="manifesto-trail"><p>Графиков, истории, аккаунта и облака здесь нет. lmon намеренно маленький и делает одну работу.</p><ul class="trail"><li>без телеметрии</li><li>без подписки</li><li>MIT</li></ul></div>
      </div>
    </div>
  </div>
</section>'''
    return f'''<section class="section" id="why">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">01 / why</span>
      <div><h2 class="section-title">Not a dashboard.<br><em>A glance.</em></h2><p class="section-lede">lmon is built for the corner of your eye. One line, one frame per second, one honest signal. Nothing extra to read.</p></div>
    </div>
    {numbers(lang)}
    <div class="dark-panel">
      <p class="eyebrow">manifesto</p>
      <div class="principles" style="margin-top:24px">
        <article class="principle"><span class="n">01 / lightness</span><h3>One binary.</h3><p>About 1 MB, CGO off, no daemons, background services or database. lmon is a utility, not a monitoring system.</p></article>
        <article class="principle"><span class="n">02 / a glance</span><h3>Colour over reading.</h3><p>State is encoded by colour: green, yellow, red. Details stay under the cursor for when you need them.</p></article>
        <article class="principle"><span class="n">03 / honesty</span><h3>Not measured — not shown.</h3><p>No sensor — a dot. No such measurement in the OS — the column hides rather than inventing data.</p></article>
      </div>
      <div class="manifesto">
        <blockquote>“Start it in a corner of the screen and, <em>from the corner of your eye</em>, you know everything is fine.”</blockquote>
        <div class="manifesto-trail"><p>No graphs, history, accounts or cloud. lmon is deliberately small and does one job.</p><ul class="trail"><li>no telemetry</li><li>no subscription</li><li>MIT</li></ul></div>
      </div>
    </div>
  </div>
</section>'''


def surfaces_section(lang):
    if lang == "ru":
        return '''<section class="section" id="surfaces">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">03 / где работает</span>
      <div><h2 class="section-title">Тот же lmon —<br><em>в разных местах.</em></h2><p class="section-lede">lmon можно запустить в терминале, добавить в tmux или Omarchy, поставить приложением на macOS или Windows. Везде — одни и те же данные, меняется только место.</p></div>
    </div>
    <div class="surfaces">
      <article class="surface"><span class="state state--live">v1.57.3</span><h3>Терминал</h3><p>Версия для терминала на macOS, Linux и Windows. Цвет, цифры, профили, вывод в JSON и код возврата для скриптов.</p><a class="arrow" href="https://github.com/martiyanov/lmon/releases/tag/v1.57.3">Релиз</a></article>
      <article class="surface"><span class="state state--live">TPM</span><h3>tmux</h3><p>Всплывающее окно по сочетанию <code>prefix + l</code>. При желании можно добавить сегмент в строку состояния. Внутри — тот же lmon.</p><a class="arrow" href="https://github.com/martiyanov/lmon-tmux">lmon-tmux</a></article>
      <article class="surface surface--omarchy"><span class="state state--live">Виджет</span><h3>Omarchy</h3><img src="/assets/img/omarchy-preview.png" width="1080" height="650" alt="Превью lmon для Omarchy: настраиваемые индикаторы и попап" loading="lazy"><p>Настраиваемые показатели в строке Omarchy. По умолчанию две шкалы, остальные можно добавить. При наведении — цифры, по клику — небольшое окно.</p><a class="arrow" href="https://plugins.omarchy.org/plugin.html?id=io.github.martiyanov.lmon">Omarchy Marketplace</a></article>
    </div>
    <div class="roadmap">
      <span class="label">дальше</span>
      <div class="road-item"><h3>Windows · установщик</h3><p>Пробная версия уже выложена. Дальше — установщик, подпись и автообновление.</p><span class="state state--soon">предпросмотр</span></div>
      <div class="road-item"><h3>macOS · Mac App Store</h3><p>Версия 1.0 отправлена на проверку Apple 23 декабря 2026.</p><span class="state state--soon">на проверке</span></div>
    </div>
  </div>
</section>'''
    return '''<section class="section" id="surfaces">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">03 / surfaces</span>
      <div><h2 class="section-title">One pulse —<br><em>different screens.</em></h2><p class="section-lede">The same measurements, the same honesty. Only the surface changes; the source of truth stays the same.</p></div>
    </div>
    <div class="surfaces">
      <article class="surface"><span class="state state--live">v1.57.3</span><h3>Terminal</h3><p>The full TUI for macOS, Linux and Windows. Colour, digits, profiles, JSON and exit-code for scripts.</p><a class="arrow" href="https://github.com/martiyanov/lmon/releases/tag/v1.57.3">Release</a></article>
      <article class="surface"><span class="state state--live">TPM</span><h3>tmux</h3><p>A popup on <code>prefix + l</code> and an optional status-line segment. lmon stays the same binary.</p><a class="arrow" href="https://github.com/martiyanov/lmon-tmux">lmon-tmux</a></article>
      <article class="surface surface--omarchy"><span class="state state--live">Bar widget</span><h3>Omarchy</h3><img src="/assets/img/omarchy-preview.png" width="1080" height="650" alt="lmon for Omarchy preview: configurable indicators and a popup" loading="lazy"><p>Configurable indicators in your Omarchy bar: two gauges by default, add the ones you need. Hover for numbers; click for the compact popup.</p><a class="arrow" href="https://plugins.omarchy.org/plugin.html?id=io.github.martiyanov.lmon">Omarchy Marketplace</a></article>
    </div>
    <div class="roadmap">
      <span class="label">next</span>
      <div class="road-item"><h3>Windows · installer</h3><p>Public preview is out. Next: installer, signing and auto-update.</p><span class="state state--soon">preview</span></div>
      <div class="road-item"><h3>macOS · Mac App Store</h3><p>Version 1.0 was submitted for Apple review on 23 December 2026.</p><span class="state state--soon">in review</span></div>
    </div>
  </div>
</section>'''


def macos_section(lang):
    if lang == "ru":
        return '''<section class="section" id="macos">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">04 / macos</span>
      <div><h2 class="section-title">Тот же lmon —<br><em>в строке меню.</em></h2><p class="section-lede">Приложение для macOS показывает выбранные показатели в строке меню. Наведите курсор, чтобы увидеть все значения. Щёлкните, чтобы открыть небольшое окно lmon. Внутри уже есть lmon.</p></div>
    </div>
    <div class="macos-release">
      <figure class="macos-shot"><img src="/assets/img/macos-popup.png" width="720" height="714" loading="lazy" alt="Попап lmon для macOS: одна колонка показателей, восемь сегментов, цвет и цифры"></figure>
      <div class="macos-copy">
        <span class="state state--live">v0.1.0 · релиз на GitHub</span>
        <h3>lmon в строке меню</h3>
        <p>Пять сегментов на показатель, одна подсказка при наведении и подробности по клику. Показатели и их порядок можно выбрать в настройках.</p>
        <ul><li>macOS 14+ · Apple Silicon и Intel</li><li>lmon 1.57.3 уже внутри</li><li>бесплатно, MIT, открытый код</li></ul>
        <div class="macos-actions"><a class="button button--solid" href="https://github.com/martiyanov/lmon-mac/releases/download/v0.1.0/lmon-0.1.0-macOS-universal.zip">Скачать для macOS <span aria-hidden="true">↓</span></a><a class="button button--ghost" href="https://github.com/martiyanov/lmon-mac/releases/tag/v0.1.0">Что нового</a></div>
        <p class="macos-note">Первая сборка подписана локально и пока не проверена Apple. При первом запуске macOS может попросить подтвердить открытие. Инструкция — в <a href="https://github.com/martiyanov/lmon-mac#install-from-github-release">README</a>. Версия для Mac App Store сейчас проходит проверку Apple.</p>
      </div>
    </div>
  </div>
</section>'''
    return '''<section class="section" id="macos">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">04 / macos</span>
      <div><h2 class="section-title">That same glance —<br><em>in your menu bar.</em></h2><p class="section-lede">lmon for macOS puts the indicators you choose in your menu bar. Hover for one tooltip with every value; click for a mini-lmon: colour, shape, digits. lmon is bundled inside the app.</p></div>
    </div>
    <div class="macos-release">
      <figure class="macos-shot"><img src="/assets/img/macos-popup.png" width="720" height="714" loading="lazy" alt="lmon for macOS popup: one column of metrics, eight segments, colour and numbers"></figure>
      <div class="macos-copy">
        <span class="state state--live">v0.1.0 · GitHub Release</span>
        <h3>lmon in your menu bar</h3>
        <p>Five segments per indicator, one tooltip for the whole group, details on click. Choose indicators and their order in Settings.</p>
        <ul><li>macOS 14+ · Apple Silicon and Intel</li><li>lmon 1.57.3 is already inside</li><li>free, MIT, open source</li></ul>
        <div class="macos-actions"><a class="button button--solid" href="https://github.com/martiyanov/lmon-mac/releases/download/v0.1.0/lmon-0.1.0-macOS-universal.zip">Download for macOS <span aria-hidden="true">↓</span></a><a class="button button--ghost" href="https://github.com/martiyanov/lmon-mac/releases/tag/v0.1.0">What's new</a></div>
        <p class="macos-note">This first build is ad-hoc signed and not notarised: macOS may ask you to approve the first launch. See the <a href="https://github.com/martiyanov/lmon-mac#install-from-github-release">README</a>. The Mac App Store version is currently in review.</p>
      </div>
    </div>
  </div>
</section>'''


def windows_section(lang):
    if lang == "ru":
        return '''<section class="section" id="windows">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">05 / windows</span>
      <div><h2 class="section-title">Тот же lmon —<br><em>и в Windows.</em></h2><p class="section-lede">В Windows 11 шкалы стоят в панели задач, рядом с погодой. В Windows 10 они находятся в области уведомлений. На панели — только цвет и форма, а цифры и подробности — в подсказке и небольшом окне.</p></div>
    </div>
    <div class="macos-release windows-release">
      <figure class="macos-shot"><img src="/assets/img/windows-taskbar.png" width="1920" height="105" loading="lazy" alt="Шкалы lmon в панели задач Windows 11 рядом с погодой"></figure>
      <div class="macos-copy">
        <span class="state state--live">v0.1.0 · релиз на GitHub</span>
        <h3>lmon для Windows</h3>
        <p>Windows 11: виджет в панели задач, без цифр и подписей. Windows 10: он же в области уведомлений. При наведении появляется подсказка со значениями, по клику — небольшое окно lmon: настройки, все показатели и кнопка запуска терминала.</p>
        <ul><li>Windows 11 · виджет панели задач</li><li>Windows 10 · область уведомлений</li><li>lmon 1.57.3 уже внутри</li></ul>
        <div class="macos-actions"><a class="button button--solid" href="https://github.com/martiyanov/lmon-windows/releases/download/v0.1.0/lmon-windows-0.1.0.zip">Скачать для Windows <span aria-hidden="true">↓</span></a><a class="button button--ghost" href="https://github.com/martiyanov/lmon-windows/releases/tag/v0.1.0">Что нового</a></div>
        <p class="macos-note">Ранняя версия: сборка не подписана, поэтому SmartScreen может показать предупреждение. Виджет для Windows 11 использует открытую библиотеку Deskband11Lib и недокументированную возможность панели задач — после обновления Windows он может перестать работать. Инструкция — в <a href="https://github.com/martiyanov/lmon-windows#readme">README</a>.</p>
      </div>
    </div>
  </div>
</section>'''
    return '''<section class="section" id="windows">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">05 / windows</span>
      <div><h2 class="section-title">The same glance —<br><em>on Windows too.</em></h2><p class="section-lede">On Windows 11 three gauges live directly in the taskbar next to the weather; on Windows 10 they sit in the notification area. Colour and shape on the bar — numbers and details on hover and click.</p></div>
    </div>
    <div class="macos-release windows-release">
      <figure class="macos-shot"><img src="/assets/img/windows-taskbar.png" width="1920" height="105" loading="lazy" alt="lmon gauges in the Windows 11 taskbar next to the weather widget"></figure>
      <div class="macos-copy">
        <span class="state state--live">v0.1.0 · GitHub Release</span>
        <h3>lmon for Windows</h3>
        <p>Windows 11: a taskbar widget with no numbers or labels. Windows 10: the same idea in the tray. Hover for one tooltip; click for a mini-lmon with all values, Settings and a terminal launch button.</p>
        <ul><li>Windows 11 · taskbar widget</li><li>Windows 10 · tray</li><li>lmon 1.57.3 is already inside</li></ul>
        <div class="macos-actions"><a class="button button--solid" href="https://github.com/martiyanov/lmon-windows/releases/download/v0.1.0/lmon-windows-0.1.0.zip">Download for Windows <span aria-hidden="true">↓</span></a><a class="button button--ghost" href="https://github.com/martiyanov/lmon-windows/releases/tag/v0.1.0">What's new</a></div>
        <p class="macos-note">Early preview: the build is unsigned and SmartScreen may warn. The Windows 11 taskbar widget uses the open-source Deskband11Lib and an undocumented taskbar surface — a Windows update may break it. See the <a href="https://github.com/martiyanov/lmon-windows#readme">README</a>.</p>
      </div>
    </div>
  </div>
</section>'''


def install_section(lang):
    ru = lang == "ru"
    if ru:
        return '''<section class="section" id="install">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">06 / установка</span>
      <div><h2 class="section-title">Как установить<br><em>lmon.</em></h2><p class="section-lede">lmon — одна программа. Выберите систему; другие способы установки, ARM-сборки и Ubuntu PPA — в README.</p></div>
    </div>
    <div class="install-grid">
      <article class="install-card"><div class="install-top"><h3>macOS</h3><span class="via">Homebrew</span></div><pre><code id="cmd-macos">brew install martiyanov/tap/lmon</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-macos" data-copied="Скопировано">Копировать</button><small>Intel и Apple Silicon</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Linux</h3><span class="via">Debian / Ubuntu</span></div><pre><code id="cmd-deb">curl -fsSLO https://github.com/martiyanov/lmon/releases/latest/download/lmon_amd64.deb
sudo dpkg -i lmon_amd64.deb</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-deb" data-copied="Скопировано">Копировать</button><small>Пакет .deb для amd64</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Fedora</h3><span class="via">COPR · 44/45</span></div><pre><code id="cmd-fedora">sudo dnf copr enable stef2k/lmon
sudo dnf install lmon</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-fedora" data-copied="Скопировано">Копировать</button><small>x86_64 и aarch64</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Windows 10/11</h3><span class="via">PowerShell</span></div><details><summary class="copy">Показать скрипт</summary><pre><code id="cmd-win">$arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
$tmp = Join-Path $env:TEMP "lmon-update"
Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
New-Item -ItemType Directory $tmp | Out-Null
curl.exe -fsSL -o "$tmp\\lmon.zip" "https://github.com/martiyanov/lmon/releases/latest/download/lmon_windows_$arch.zip"
Expand-Archive -Path "$tmp\\lmon.zip" -DestinationPath $tmp -Force
Move-Item -Force "$tmp\\lmon.exe" "$env:LOCALAPPDATA\\Microsoft\\WindowsApps\\lmon.exe"
lmon --version</code></pre></details><div class="install-foot"><small>Цвета лучше видны в Windows Terminal</small></div></article>
      <article class="install-card"><div class="install-top"><h3>tmux</h3><span class="via">TPM</span></div><pre><code id="cmd-tmux">set -g @plugin 'martiyanov/lmon-tmux'</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-tmux" data-copied="Скопировано">Копировать</button><small>Окно по prefix + l · <code>@lmon-status 'on'</code> — сегмент в строке состояния</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Omarchy</h3><span class="via">Плагин Omarchy</span></div><pre><code id="cmd-omarchy">omarchy plugin add https://github.com/martiyanov/omarchy-lmon.git --enable</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-omarchy" data-copied="Скопировано">Копировать</button><small>Нужен установленный lmon</small></div></article>
    </div>
    <p class="install-more">Другие системы, ARM-сборки и Ubuntu PPA — в <a href="https://github.com/martiyanov/lmon/blob/main/README.ru.md">README</a>. Всё бесплатно, исходный код открыт.</p>
    <div class="quick-lines"><h3>Первые команды</h3><ul><li><span>$</span> lmon</li><li><span>$</span> lmon --bars</li><li><span>$</span> lmon --once --json</li></ul></div>
  </div>
</section>'''
    return '''<section class="section" id="install">
  <div class="wrap">
    <div class="section-head">
      <span class="section-index">06 / install</span>
      <div><h2 class="section-title">Into your corner —<br><em>in one command.</em></h2><p class="section-lede">lmon is one binary. Choose your platform; other options and details live in the README.</p></div>
    </div>
    <div class="install-grid">
      <article class="install-card"><div class="install-top"><h3>macOS</h3><span class="via">Homebrew</span></div><pre><code id="cmd-macos">brew install martiyanov/tap/lmon</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-macos" data-copied="Copied">Copy</button><small>x86_64 and Apple Silicon</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Linux</h3><span class="via">Debian / Ubuntu</span></div><pre><code id="cmd-deb">curl -fsSLO https://github.com/martiyanov/lmon/releases/latest/download/lmon_amd64.deb
sudo dpkg -i lmon_amd64.deb</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-deb" data-copied="Copied">Copy</button><small>amd64 .deb</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Fedora</h3><span class="via">COPR · 44/45</span></div><pre><code id="cmd-fedora">sudo dnf copr enable stef2k/lmon
sudo dnf install lmon</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-fedora" data-copied="Copied">Copy</button><small>x86_64 and aarch64</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Windows 10/11</h3><span class="via">PowerShell</span></div><details><summary class="copy">Show script</summary><pre><code id="cmd-win">$arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
$tmp = Join-Path $env:TEMP "lmon-update"
Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
New-Item -ItemType Directory $tmp | Out-Null
curl.exe -fsSL -o "$tmp\\lmon.zip" "https://github.com/martiyanov/lmon/releases/latest/download/lmon_windows_$arch.zip"
Expand-Archive -Path "$tmp\\lmon.zip" -DestinationPath $tmp -Force
Move-Item -Force "$tmp\\lmon.exe" "$env:LOCALAPPDATA\\Microsoft\\WindowsApps\\lmon.exe"
lmon --version</code></pre></details><div class="install-foot"><small>Windows Terminal recommended for colours and width</small></div></article>
      <article class="install-card"><div class="install-top"><h3>tmux</h3><span class="via">TPM</span></div><pre><code id="cmd-tmux">set -g @plugin 'martiyanov/lmon-tmux'</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-tmux" data-copied="Copied">Copy</button><small>prefix + l · <code>@lmon-status 'on'</code> is optional</small></div></article>
      <article class="install-card"><div class="install-top"><h3>Omarchy</h3><span class="via">Shell plugin</span></div><pre><code id="cmd-omarchy">omarchy plugin add https://github.com/martiyanov/omarchy-lmon.git --enable</code></pre><div class="install-foot"><button class="copy" type="button" data-copy="cmd-omarchy" data-copied="Copied">Copy</button><small>Requires lmon</small></div></article>
    </div>
    <p class="install-more">Other platforms, ARM builds and the Ubuntu PPA are in the <a href="https://github.com/martiyanov/lmon/blob/main/README.md">README</a>. Free and open source.</p>
    <div class="quick-lines"><h3>First glance</h3><ul><li><span>$</span> lmon</li><li><span>$</span> lmon --bars</li><li><span>$</span> lmon --once --json</li></ul></div>
  </div>
</section>'''


def hero(lang):
    if lang == "ru":
        return f'''<main id="main">
<section class="hero">
  <div class="wrap hero-grid">
    <div class="hero-copy">
      <p class="eyebrow">lmon · v1.57.3</p>
      <h1>Один взгляд —<br><em>и всё понятно.</em></h1>
      <p class="hero-lede">lmon показывает, всё ли в порядке с компьютером: сеть, процессор, память, температуру и диск. В терминале или в строке меню — одна строка. Цвет сразу говорит о главном, цифры — если нужно точнее.</p>
      <div class="hero-actions"><a class="button button--solid" href="https://github.com/martiyanov/lmon/releases/tag/v1.57.3">Скачать lmon 1.57.3 <span aria-hidden="true">↓</span></a><a class="button" href="#install">Установить <span aria-hidden="true">→</span></a></div>
      <ul class="hero-meta"><li>macOS</li><li>Linux</li><li>Windows</li><li>MIT</li></ul>
    </div>
    <div class="hero-visual">
      <figure class="shot">
        <span class="shot-badge" aria-hidden="true">раз в секунду</span>
        <img src="/assets/img/screenshot-hybrid.png" width="309" height="310" alt="Окно терминала lmon --hybrid --cpu: цветные столбцы сети, нагрузки, памяти и температуры">
        <figcaption><span>настоящий вывод lmon</span><span>lmon --hybrid --cpu</span></figcaption>
      </figure>
    </div>
  </div>
</section>
{tape(lang)}
'''
    return f'''<main id="main">
<section class="hero">
  <div class="wrap hero-grid">
    <div class="hero-copy">
      <p class="eyebrow">lmon · v1.57.3</p>
      <h1>See what’s happening<br><em>at a glance.</em></h1>
      <p class="hero-lede">lmon keeps the system metrics you care about in your terminal or system bar. Colour first, shape next, numbers when you need the details.</p>
      <div class="hero-actions"><a class="button button--solid" href="https://github.com/martiyanov/lmon/releases/tag/v1.57.3">Download 1.57.3 <span aria-hidden="true">↓</span></a><a class="button" href="#install">Install <span aria-hidden="true">→</span></a></div>
      <ul class="hero-meta"><li>macOS</li><li>Linux</li><li>Windows</li><li>MIT</li></ul>
    </div>
    <div class="hero-visual">
      <figure class="shot">
        <span class="shot-badge" aria-hidden="true">1 frame / sec</span>
        <img src="/assets/img/screenshot-hybrid.png" width="309" height="310" alt="lmon --hybrid --cpu terminal window: coloured network, load, memory and temperature columns">
        <figcaption><span>actual lmon output</span><span>lmon --hybrid --cpu</span></figcaption>
      </figure>
    </div>
  </div>
</section>
{tape(lang)}
'''


def build_home(lang):
    ru = lang == "ru"
    intro = hero(lang) + why_section(lang) + modes_section(lang) + surfaces_section(lang) + macos_section(lang) + windows_section(lang) + install_section(lang) + '\n</main>\n' + footer(lang) + '\n<script src="/assets/site.js"></script>\n</body>\n</html>\n'
    if ru:
        h = head("ru", "lmon — показатели компьютера в одной строке", "lmon показывает сеть, процессор, память, температуру и диск в терминале, строке меню macOS и на панели задач Windows. Бесплатно, с открытым кодом, без телеметрии.", "/", "lmon показывает основные показатели компьютера в одной строке: сеть, процессор, память, температуру и диск. Есть версии для терминала, macOS, Windows, tmux и Omarchy.")
        return h + header("ru") + intro
    h = head("en", "lmon — see what’s happening at a glance", "lmon keeps the system metrics you care about in your terminal or system bar. Colour first, shape next, numbers when you need the details. macOS, Linux and Windows.", "/en/", "lmon shows the system metrics you care about in your terminal or system bar: colour first, shape next, numbers when you need details. A configurable Omarchy bar widget and a tmux plugin.")
    return h + header("en") + intro


def donate_page(lang):
    ru = lang == "ru"
    if ru:
        h = head("ru", "Поддержать lmon — донаты в TON", "Поддержать разработку lmon: добровольный донат в TON или USDT в сети TON. lmon остаётся бесплатным, открытым и без телеметрии.", "/donate/", None, "website")
        body = f'''<main id="main" class="wrap" style="padding-bottom:20px">
  <a class="back-link" href="/">← На главную</a>
  <p class="eyebrow" style="margin-top:30px">поддержать</p>
  <h1 class="page-title">Спасибо, что<br><em>пользуетесь lmon.</em></h1>
  <p class="donate-lede">lmon бесплатный, с открытым кодом и без телеметрии. Если он вам пригодился, разработку можно поддержать — добровольно и без каких-либо обязательств. Это не оплата услуги.</p>
  <div class="donate-card">
    <img src="/assets/img/donate-ton.png" width="296" height="296" alt="QR-код TON-адреса lmon">
    <div>
      <h2>TON</h2>
      <p>Принимаю TON и USDT в сети TON. Отправляйте только в сети TON.</p>
      <div class="donate-address"><code id="ton-address">{ADDR}</code><button class="button button--solid" type="button" data-copy="ton-address" data-copied="Скопировано">Скопировать</button></div>
      <p class="donate-note">Можно отсканировать QR-код или скопировать адрес. Спасибо.</p>
    </div>
  </div>
  <div class="donate-grid">
    <article class="install-card"><h3>На что идут донаты</h3><p>Разработка, тестовые машины с macOS и Windows, домен и сертификат для подписи приложений.</p></article>
    <article class="install-card"><h3>Без подписки</h3><p>lmon остаётся бесплатным и открытым. Донат не открывает дополнительных функций — платных тарифов у lmon нет.</p></article>
  </div>
  <div class="footer-bottom" style="margin-top:52px"><span>© 2026 martiyanov · MIT</span><span><a href="https://github.com/martiyanov/lmon">GitHub</a> · <a href="/en/donate/" lang="en">English</a></span></div>
</main>
<script src="/assets/site.js"></script>
</body>
</html>
'''
        return h + body
    h = head("en", "Support lmon — TON donations", "Support lmon development with a voluntary TON or USDT (TON network) donation. lmon stays free, open source and telemetry-free.", "/en/donate/", None, "website")
    body = f'''<main id="main" class="wrap" style="padding-bottom:20px">
  <a class="back-link" href="/en/">← Home</a>
  <p class="eyebrow" style="margin-top:30px">support</p>
  <h1 class="page-title">Thank you for<br><em>using lmon.</em></h1>
  <p class="donate-lede">lmon is free, open source and telemetry-free. If it helps you every day, you can support its development — voluntarily and with no obligations. A donation is not a payment for a service.</p>
  <div class="donate-card">
    <img src="/assets/img/donate-ton.png" width="296" height="296" alt="QR code for the lmon TON address">
    <div>
      <h2>TON</h2>
      <p>TON and USDT on the TON network. Send only on the TON network.</p>
      <div class="donate-address"><code id="ton-address">{ADDR}</code><button class="button button--solid" type="button" data-copy="ton-address" data-copied="Copied">Copy address</button></div>
      <p class="donate-note">Scan the QR or copy the address. Thank you.</p>
    </div>
  </div>
  <div class="donate-grid">
    <article class="install-card"><h3>What donations support</h3><p>Development time, macOS and Windows test environments, the domain and an app-signing certificate.</p></article>
    <article class="install-card"><h3>No subscription</h3><p>lmon remains free and open source. A donation does not buy features or unlock a paid tier.</p></article>
  </div>
  <div class="footer-bottom" style="margin-top:52px"><span>© 2026 martiyanov · MIT</span><span><a href="https://github.com/martiyanov/lmon">GitHub</a> · <a href="/donate/" lang="ru">Русский</a></span></div>
</main>
<script src="/assets/site.js"></script>
</body>
</html>
'''
    return h + body



def privacy_page(lang):
    if lang == "ru":
        h = head("ru", "Конфиденциальность — lmon", "Какие данные использует lmon для macOS: настройки хранятся на Mac, сетевые запросы идут напрямую с компьютера, статистика использования не собирается.", "/privacy/", None, "website")
        body = f'''<main id="main" class="wrap" style="padding-bottom:20px">
  <a class="back-link" href="/">← На главную</a>
  <p class="eyebrow" style="margin-top:30px">конфиденциальность</p>
  <h1 class="page-title">Что знает<br><em>lmon.</em></h1>
  <p class="donate-lede">lmon для macOS не собирает персональные данные, не показывает рекламу и не отправляет разработчику статистику использования.</p>
  <div class="donate-grid">
    <article class="install-card"><h3>Что хранится на Mac</h3><p>Только настройки приложения: какие показатели показывать, их порядок и интервал обновления. Эти данные остаются на вашем компьютере и никуда не отправляются.</p></article>
    <article class="install-card"><h3>Что уходит в сеть</h3><p>Встроенный lmon проверяет задержку до 8.8.8.8 и вашего шлюза с помощью ICMP (ping). Запросы идут напрямую с вашего компьютера в вашу сеть; разработчик их не получает.</p></article>
    <article class="install-card"><h3>Сайт</h3><p>Сайт lmon.martiyanov.com подключает Яндекс.Метрику. Она собирает обезличенную статистику посещений по cookie. Это относится только к сайту, а не к приложению.</p></article>
    <article class="install-card"><h3>Вопросы</h3><p>Пишите на <a href="mailto:martiyanov@gmail.com">martiyanov@gmail.com</a> или заводите issue в <a href="https://github.com/martiyanov/lmon-mac/issues">lmon-mac на GitHub</a>.</p></article>
  </div>
  <p class="macos-note" style="color:var(--ink-soft); font-size:13px; margin-top:24px">Обновлено 23 декабря 2026 года.</p>
  <div class="footer-bottom" style="margin-top:52px"><span>© 2026 martiyanov · MIT</span><span><a href="https://github.com/martiyanov/lmon">GitHub</a> · <a href="/en/privacy/" lang="en">English</a></span></div>
</main>
<script src="/assets/site.js"></script>
</body>
</html>
'''
        return h + body
    h = head("en", "Privacy — lmon", "What lmon for macOS uses: settings stay on your Mac, network probes go directly from your computer, and no usage analytics are collected.", "/en/privacy/", None, "website")
    body = f'''<main id="main" class="wrap" style="padding-bottom:20px">
  <a class="back-link" href="/en/">← Home</a>
  <p class="eyebrow" style="margin-top:30px">privacy</p>
  <h1 class="page-title">What lmon<br><em>knows.</em></h1>
  <p class="donate-lede">lmon for macOS does not collect personal data, show ads or send usage analytics to the developer.</p>
  <div class="donate-grid">
    <article class="install-card"><h3>What stays on your Mac</h3><p>Only app settings: which indicators to show, their order and refresh interval. This data stays on your computer and is not sent anywhere.</p></article>
    <article class="install-card"><h3>What goes over the network</h3><p>The bundled lmon measures latency to 8.8.8.8 and your gateway with ICMP (ping). Requests go directly from your computer to your network; the developer does not receive them.</p></article>
    <article class="install-card"><h3>The website</h3><p>lmon.martiyanov.com uses Yandex.Metrica, which collects anonymised visit statistics with cookies. That applies to the website only, not to the app.</p></article>
    <article class="install-card"><h3>Questions</h3><p>Email <a href="mailto:martiyanov@gmail.com">martiyanov@gmail.com</a> or open an issue on <a href="https://github.com/martiyanov/lmon-mac/issues">lmon-mac on GitHub</a>.</p></article>
  </div>
  <p class="macos-note" style="color:var(--ink-soft); font-size:13px; margin-top:24px">Updated 23 December 2026.</p>
  <div class="footer-bottom" style="margin-top:52px"><span>© 2026 martiyanov · MIT</span><span><a href="https://github.com/martiyanov/lmon">GitHub</a> · <a href="/privacy/" lang="ru">Русский</a></span></div>
</main>
<script src="/assets/site.js"></script>
</body>
</html>
'''
    return h + body


def not_found():
    return '''<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>404 — lmon</title>
<meta name="robots" content="noindex">
<meta name="theme-color" content="#f1eee4">
<link rel="icon" href="/favicon.svg" type="image/svg+xml">
<link rel="stylesheet" href="/assets/site.css">
</head>
<body>
<header class="site-header"><div class="wrap header-inner"><a class="brand" href="/"><img src="/favicon.svg" width="30" height="30" alt="">lmon</a></div></header>
<main class="wrap error-page" id="main"><div><p class="eyebrow">404 / не найдено</p><p class="code">404.</p><h1 class="section-title">Страница <em>не найдена.</em></h1><p class="section-lede">Такой страницы нет. Возможно, она переехала. <span lang="en">This page is not here.</span></p><p><a class="button" href="/">На главную</a> <a class="button button--ghost" href="/en/">English home</a></p></div></main>
</body>
</html>
'''


def main():
    for lang in ("ru", "en"):
        if lang == "ru":
            (ROOT / "index.html").write_text(build_home("ru"))
            (ROOT / "donate" / "index.html").write_text(donate_page("ru"))
            (ROOT / "privacy").mkdir(exist_ok=True); (ROOT / "privacy" / "index.html").write_text(privacy_page("ru"))
        else:
            (ROOT / "en").mkdir(exist_ok=True); (ROOT / "en" / "index.html").write_text(build_home("en"))
            (ROOT / "en" / "donate").mkdir(parents=True, exist_ok=True); (ROOT / "en" / "donate" / "index.html").write_text(donate_page("en"))
            (ROOT / "en" / "privacy").mkdir(parents=True, exist_ok=True); (ROOT / "en" / "privacy" / "index.html").write_text(privacy_page("en"))
    (ROOT / "404.html").write_text(not_found())
    (ROOT / "sitemap.xml").write_text('''<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">
  <url><loc>https://lmon.martiyanov.com/</loc><lastmod>2026-12-23</lastmod><changefreq>weekly</changefreq><priority>1.0</priority><xhtml:link rel="alternate" hreflang="ru" href="https://lmon.martiyanov.com/"/><xhtml:link rel="alternate" hreflang="en" href="https://lmon.martiyanov.com/en/"/><xhtml:link rel="alternate" hreflang="x-default" href="https://lmon.martiyanov.com/en/"/></url>
  <url><loc>https://lmon.martiyanov.com/en/</loc><lastmod>2026-12-23</lastmod><changefreq>weekly</changefreq><priority>0.9</priority><xhtml:link rel="alternate" hreflang="ru" href="https://lmon.martiyanov.com/"/><xhtml:link rel="alternate" hreflang="en" href="https://lmon.martiyanov.com/en/"/><xhtml:link rel="alternate" hreflang="x-default" href="https://lmon.martiyanov.com/en/"/></url>
  <url><loc>https://lmon.martiyanov.com/donate/</loc><lastmod>2026-12-23</lastmod><changefreq>monthly</changefreq><priority>0.5</priority><xhtml:link rel="alternate" hreflang="ru" href="https://lmon.martiyanov.com/donate/"/><xhtml:link rel="alternate" hreflang="en" href="https://lmon.martiyanov.com/en/donate/"/><xhtml:link rel="alternate" hreflang="x-default" href="https://lmon.martiyanov.com/en/donate/"/></url>
  <url><loc>https://lmon.martiyanov.com/en/donate/</loc><lastmod>2026-12-23</lastmod><changefreq>monthly</changefreq><priority>0.4</priority><xhtml:link rel="alternate" hreflang="ru" href="https://lmon.martiyanov.com/donate/"/><xhtml:link rel="alternate" hreflang="en" href="https://lmon.martiyanov.com/en/donate/"/><xhtml:link rel="alternate" hreflang="x-default" href="https://lmon.martiyanov.com/en/donate/"/></url>
  <url><loc>https://lmon.martiyanov.com/privacy/</loc><lastmod>2026-12-23</lastmod><changefreq>monthly</changefreq><priority>0.3</priority><xhtml:link rel="alternate" hreflang="ru" href="https://lmon.martiyanov.com/privacy/"/><xhtml:link rel="alternate" hreflang="en" href="https://lmon.martiyanov.com/en/privacy/"/><xhtml:link rel="alternate" hreflang="x-default" href="https://lmon.martiyanov.com/en/privacy/"/></url>
  <url><loc>https://lmon.martiyanov.com/en/privacy/</loc><lastmod>2026-12-23</lastmod><changefreq>monthly</changefreq><priority>0.3</priority><xhtml:link rel="alternate" hreflang="ru" href="https://lmon.martiyanov.com/privacy/"/><xhtml:link rel="alternate" hreflang="en" href="https://lmon.martiyanov.com/en/privacy/"/><xhtml:link rel="alternate" hreflang="x-default" href="https://lmon.martiyanov.com/en/privacy/"/></url>
</urlset>
''')
    (ROOT / "robots.txt").write_text("User-agent: *\nAllow: /\n\nSitemap: https://lmon.martiyanov.com/sitemap.xml\n")
    # verification file from the old site
    old = ROOT.parent / "docs" / "yandex_f04d1d7c4bcba53c.html"
    if old.exists():
        (ROOT / "yandex_f04d1d7c4bcba53c.html").write_text(old.read_text())


if __name__ == "__main__":
    main()
