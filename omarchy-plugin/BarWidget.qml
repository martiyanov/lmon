import QtQuick
import Quickshell.Io
import qs.Ui
import qs.Commons

BarWidget {
  id: root
  moduleName: "io.github.martiyanov.lmon"

  implicitWidth: button.implicitWidth
  implicitHeight: button.implicitHeight

  property var payload: null
  property string lastError: ""
  property double lastUpdate: 0

  readonly property string columns: String(setting("cols", "NGCMTUS"))
  readonly property int pollMs: Math.max(1000, Number(setting("interval", 3)) * 1000)
  readonly property bool opened: panelLoader.item ? panelLoader.item.opened === true : false

  readonly property var cols: payload && Array.isArray(payload.columns) ? payload.columns : []

  readonly property string stateGlyph: {
    if (lastError !== "") return "●"
    var worst = "ok"
    for (var i = 0; i < cols.length; i++) {
      var s = String(cols[i].state || "ok")
      if (s === "critical" || s === "no_reply") worst = "critical"
      else if (s === "warning" && worst !== "critical") worst = "warning"
    }
    if (worst === "critical") return "●"
    if (worst === "warning") return "◐"
    return "○"
  }

  readonly property string summaryLabel: {
    if (lastError !== "") return "lmon !"
    if (!payload) return "lmon"
    var cpu = null
    var mem = null
    for (var i = 0; i < cols.length; i++) {
      if (cols[i].id === "C") cpu = cols[i]
      if (cols[i].id === "M") mem = cols[i]
    }
    var text = "lmon"
    if (cpu && cpu.value !== null && cpu.value !== undefined) text += " " + String(cpu.value) + "%"
    if (mem && mem.value !== null && mem.value !== undefined) text += " " + String(mem.value) + "%"
    return text
  }

  readonly property string tooltip: {
    if (lastError !== "") return "lmon: " + lastError + " — click for details"
    if (!payload) return "lmon: waiting for first sample"
    return "lmon — click for details; " + String(cols.length) + " columns"
  }

  function refresh() {
    if (probe.running) return
    probe.running = true
  }

  function apply(raw) {
    try {
      var data = JSON.parse(String(raw || "").trim())
      if (!data || !Array.isArray(data.columns)) throw new Error("unexpected JSON")
      root.payload = data
      root.lastError = ""
      root.lastUpdate = Date.now()
    } catch (e) {
      root.lastError = "bad lmon JSON"
    }
  }

  function togglePanel() {
    if (panelLoader.item) panelLoader.item.toggle()
  }

  function open() {
    if (panelLoader.item) panelLoader.item.open("{}")
  }

  function close() {
    if (panelLoader.item) panelLoader.item.close()
  }

  function injectPanel() {
    var target = panelLoader.item
    if (!target) return
    if ("bar" in target) target.bar = root.bar
    if ("anchorItem" in target) target.anchorItem = button
    if ("hostWidget" in target) target.hostWidget = root
  }

  onBarChanged: injectPanel()

  Timer {
    interval: root.pollMs
    running: true
    repeat: true
    triggeredOnStart: true
    onTriggered: root.refresh()
  }

  Process {
    id: probe
    command: ["lmon", "--once", "--json", "--no-hints", "--cols", root.columns]
    stdout: StdioCollector {
      waitForEnd: true
      onStreamFinished: root.apply(String(text || ""))
    }
    onExited: function(exitCode) {
      if (exitCode !== 0) root.lastError = "lmon exited with " + String(exitCode)
    }
  }

  BarIconButton {
    id: button
    anchors.fill: parent
    bar: root.bar
    text: root.stateGlyph
    labelText: root.summaryLabel
    active: root.lastError !== "" || root.stateGlyph === "●"
    tooltipText: root.tooltip
    onPressed: function(button) {
      if (button === Qt.LeftButton) root.togglePanel()
      else root.refresh()
    }
  }

  Loader {
    id: panelLoader
    active: true
    source: Qt.resolvedUrl("Panel.qml")
    visible: false
    onLoaded: {
      root.injectPanel()
      Qt.callLater(root.injectPanel)
    }
  }
}
