(function () {
  'use strict';

  // Accessible output-mode tabs. Without JS all six panels remain visible.
  var tabs = Array.prototype.slice.call(document.querySelectorAll('[role="tab"][data-mode]'));
  var panels = Array.prototype.slice.call(document.querySelectorAll('.mode-panel'));
  if (tabs.length && panels.length) {
    var select = function (mode, focus) {
      tabs.forEach(function (tab) {
        var on = tab.getAttribute('data-mode') === mode;
        tab.setAttribute('aria-selected', on ? 'true' : 'false');
        tab.tabIndex = on ? 0 : -1;
        if (on && focus) tab.focus();
      });
      panels.forEach(function (panel) {
        panel.classList.toggle('is-active', panel.getAttribute('data-panel') === mode);
      });
    };

    var modeTabs = document.querySelector('.mode-tabs');
    var modePanels = document.querySelector('.mode-panels');
    var autoplayToggle = document.querySelector('[data-mode-autoplay]');
    var reduceMotion = window.matchMedia ? window.matchMedia('(prefers-reduced-motion: reduce)') : null;
    var userPaused = !!(reduceMotion && reduceMotion.matches);
    var hold = false;
    var timer = null;

    var updateToggle = function () {
      if (!autoplayToggle) return;
      autoplayToggle.textContent = userPaused
        ? autoplayToggle.getAttribute('data-label-play')
        : autoplayToggle.getAttribute('data-label-pause');
      autoplayToggle.setAttribute('aria-pressed', userPaused ? 'true' : 'false');
    };
    var stopTimer = function () {
      if (timer) { window.clearInterval(timer); timer = null; }
    };
    var startTimer = function () {
      stopTimer();
      updateToggle();
      if (userPaused || hold || document.hidden || (reduceMotion && reduceMotion.matches)) return;
      timer = window.setInterval(function () {
        if (hold || userPaused || document.hidden) return;
        var active = 0;
        tabs.forEach(function (tab, index) {
          if (tab.getAttribute('aria-selected') === 'true') active = index;
        });
        select(tabs[(active + 1) % tabs.length].getAttribute('data-mode'), false);
      }, 5000);
    };

    tabs.forEach(function (tab, i) {
      tab.tabIndex = tab.getAttribute('aria-selected') === 'true' ? 0 : -1;
      tab.addEventListener('click', function () {
        select(tab.getAttribute('data-mode'), false);
        startTimer();
      });
      tab.addEventListener('keydown', function (e) {
        var next = null;
        if (e.key === 'ArrowDown' || e.key === 'ArrowRight') next = tabs[(i + 1) % tabs.length];
        if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') next = tabs[(i - 1 + tabs.length) % tabs.length];
        if (e.key === 'Home') next = tabs[0];
        if (e.key === 'End') next = tabs[tabs.length - 1];
        if (next) {
          e.preventDefault();
          select(next.getAttribute('data-mode'), true);
          startTimer();
        }
      });
    });

    if (autoplayToggle) {
      autoplayToggle.addEventListener('click', function () {
        userPaused = !userPaused;
        startTimer();
      });
    }
    if (modePanels) {
      modePanels.addEventListener('mouseenter', function () { hold = true; stopTimer(); });
      modePanels.addEventListener('mouseleave', function () { hold = false; startTimer(); });
    }
    if (modeTabs) {
      modeTabs.addEventListener('focusin', function () { hold = true; stopTimer(); });
      modeTabs.addEventListener('focusout', function (e) {
        if (!e.relatedTarget || !modeTabs.contains(e.relatedTarget)) { hold = false; startTimer(); }
      });
    }
    document.addEventListener('visibilitychange', startTimer);
    if (reduceMotion) {
      if (reduceMotion.addEventListener) reduceMotion.addEventListener('change', startTimer);
      else if (reduceMotion.addListener) reduceMotion.addListener(startTimer);
    }
    startTimer();
  }

  function fallbackCopy(text) {
    var area = document.createElement('textarea');
    area.value = text;
    area.setAttribute('readonly', '');
    area.style.position = 'fixed';
    area.style.left = '-9999px';
    document.body.appendChild(area);
    area.select();
    var ok = false;
    try { ok = document.execCommand('copy'); } catch (e) {}
    document.body.removeChild(area);
    return ok;
  }

  Array.prototype.forEach.call(document.querySelectorAll('[data-copy]'), function (button) {
    button.addEventListener('click', function () {
      var target = document.getElementById(button.getAttribute('data-copy'));
      if (!target) return;
      var text = target.innerText.trim();
      var done = function () {
        var old = button.textContent;
        button.textContent = button.getAttribute('data-copied') || 'Copied';
        button.classList.add('is-copied');
        window.setTimeout(function () { button.textContent = old; button.classList.remove('is-copied'); }, 1600);
      };
      if (navigator.clipboard && window.isSecureContext) {
        navigator.clipboard.writeText(text).then(done).catch(function () {
          if (fallbackCopy(text)) done();
        });
      } else if (fallbackCopy(text)) {
        done();
      }
    });
  });
})();
