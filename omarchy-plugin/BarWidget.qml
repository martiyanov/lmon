import QtQuick
import Quickshell.Io
import qs.Ui
import qs.Commons

BarWidget {
  id: root
  moduleName: "io.github.martiyanov.lmon"

  property var payload: null
  property string lastError: ""
  property double lastUpdate: 0

  readonly property string barItems: String(setting("items", "CM"))
  readonly property string panelCols: String(setting("cols", "NGLMTC"))
  readonly property string barStyle: String(setting("style", "text")).toLowerCase() === "blocks" ? "blocks" : "text"
  readonly property int pollMs: Math.max(1000, Number(setting("interval", 5)) * 1000)
  readonly property bool opened: panelLoader.item ? panelLoader.item.opened === true : false

  readonly property var percentIds: ({ C: true, M: true, S: true, U: true, I: true, P: true, B: true, F: true })

  readonly property string queryCols: {
    var seen = ({})
    var out = []
    var all = tokens(root.panelCols).concat(tokens(root.barItems))
    for (var i = 0; i < all.length; i++) {
      var key = String(all[i]).toUpperCase()
      if (!seen[key]) {
        seen[key] = true
        out.push(all[i])
      }
    }
    return out.join(",")
  }

  readonly property var dataCols: payload && Array.isArray(payload.columns) ? payload.columns : []

  readonly property var barRows: {
    var ids = tokens(root.barItems)
    if (ids.length === 0) ids = ["C", "M"]
    var out = []
    for (var i = 0; i < ids.length; i++) {
      var c = columnFor(ids[i])
      if (c) out.push(c)
      else out.push({ id: ids[i], head: ids[i], value: null, state: "blank", missing: true })
    }
    return out
  }

  function tokens(raw) {
    var parts = String(raw || "").toUpperCase().replace(/[^A-Z0-9]+/g, "")
    var out = []
    for (var i = 0; i < parts.length; i++) out.push(parts.charAt(i))
    return out
  }

  function columnFor(id) {
    for (var i = 0; i < root.dataCols.length; i++) {
      if (String(root.dataCols[i].id).toUpperCase() === String(id).toUpperCase()) return root.dataCols[i]
    }
    return null
  }

  function isPercent(id) {
    return root.percentIds[String(id).toUpperCase()] === true
  }

  function valueText(col) {
    if (!col) return "·"
    var state = String(col.state || "blank")
    if (state === "no_reply") return "..."
    if (state === "no_sensor" || state === "blank") return "·"
    if (col.value === null || col.value === undefined) return "·"
    var s = String(col.value)
    if (isPercent(col.id)) return s + "%"
    var id = String(col.id).toUpperCase()
    if (id === "N" || id === "G" || id === "A") return s + "ms"
    return s
  }

  function itemText(col) {
    var head = root.barStyle === "text" ? String(col.head || col.id) : String(col.id || col.head)
    if (root.lastError !== "" || !root.payload) return head + " ·"
    var state = String(col.state || "blank")
    if (root.barStyle === "blocks" && isPercent(col.id)) {
      if (state === "no_reply") return head + " ..."
      if (state === "no_sensor" || state === "blank" || col.value === null || col.value === undefined)
        return head + " ·"
      var filled = Math.max(0, Math.min(3, Math.round(Number(col.value) / 100 * 3)))
      var cells = ""
      for (var i = 0; i < 3; i++) cells += (i < filled ? "█" : "░")
      return head + " " + cells
    }
    return head + " " + valueText(col)
  }

  function stateColor(state) {
    if (state === "critical" || state === "no_reply") {
      return root.bar && root.bar.urgent ? root.bar.urgent : "#ff6b6b"
    }
    if (state === "warning") return "#ffd166"
    if (state === "no_sensor" || state === "blank") return "#7f9185"
    return "#7ee787"
  }

  function itemColor(col) {
    if (root.lastError !== "") return stateColor("critical")
    if (!col) return stateColor("blank")
    return stateColor(String(col.state || "blank"))
  }

  function itemTooltip(col) {
    if (root.lastError !== "") return "lmon: " + root.lastError + " — click for details"
    if (!root.payload) return "lmon: waiting for first sample"
    var head = String(col.head || col.id)
    if (col.value === null || col.value === undefined) {
      return head + ": " + (String(col.state) === "no_sensor" ? "no sensor" : "no reply") + " — click for details"
    }
    return head + ": " + valueText(col) + " (" + String(col.state || "blank") + ") — click for details"
  }

  function refresh() {
    if (probe.running) return
    probe.running = true
  }

  function fail(message) {
    root.payload = null
    root.lastError = message
    root.lastUpdate = 0
  }

  function apply(raw) {
    try {
      var data = JSON.parse(String(raw || "").trim())
      if (!data || !Array.isArray(data.columns)) throw new Error("unexpected JSON")
      root.payload = data
      root.lastError = ""
      root.lastUpdate = Date.now()
    } catch (e) {
      root.fail("invalid JSON from lmon")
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

  function syncPanel() {
    var target = panelLoader.item
    if (!target) return
    if ("payload" in target) target.payload = root.payload
    if ("error" in target) target.error = root.lastError
    if ("columns" in target) target.columns = root.panelCols
  }

  function injectPanel() {
    var target = panelLoader.item
    if (!target) return
    if ("bar" in target) target.bar = root.bar
    if ("anchorItem" in target) target.anchorItem = root
    if ("hostWidget" in target) target.hostWidget = root
    syncPanel()
  }

  onBarChanged: injectPanel()
  onPayloadChanged: syncPanel()
  onLastErrorChanged: syncPanel()
  onPanelColsChanged: syncPanel()

  Timer {
    interval: root.pollMs
    running: true
    repeat: true
    triggeredOnStart: true
    onTriggered: root.refresh()
  }

  Timer {
    id: probeTimeout
    interval: Math.max(5000, root.pollMs * 2)
    running: probe.running
    onTriggered: {
      if (probe.running) {
        probe.running = false
        root.fail("lmon did not answer in time")
      }
    }
  }

  Process {
    id: probe
    command: ["lmon", "--once", "--json", "--no-hints", "--cols", root.queryCols]
    stdout: StdioCollector {
      waitForEnd: true
      onStreamFinished: root.apply(String(text || ""))
    }
    onExited: function(exitCode) {
      // lmon may exit non-zero for warning/critical states; a valid JSON body
      // is still a successful reading. Only fail when no payload was parsed.
      if (exitCode !== 0 && root.payload === null) root.fail("lmon exited with " + String(exitCode))
    }
  }

  Row {
    id: barRow
    spacing: 6

    Repeater {
      model: root.barRows
      delegate: WidgetButton {
        required property var modelData
        bar: root.bar
        text: root.itemText(modelData)
        foreground: root.itemColor(modelData)
        fontFamily: root.bar ? root.bar.fontFamily : Style.font.family
        horizontalMargin: 3
        tooltipText: root.itemTooltip(modelData)
        onPressed: function(button) {
          if (button === Qt.LeftButton) root.togglePanel()
          else root.refresh()
        }
      }
    }
  }

  implicitWidth: Math.max(1, barRow.childrenRect.width)
  implicitHeight: Math.max(1, barRow.childrenRect.height)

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
