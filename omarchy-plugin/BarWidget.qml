import QtQuick
import Quickshell.Io
import qs.Ui
import qs.Commons
import qs.Commons as Commons

BarWidget {
  id: root
  moduleName: "io.github.martiyanov.lmon"

  property var payload: null
  property string lastError: ""
  property double lastUpdate: 0

  readonly property string barItems: String(setting("items", "CM"))
  readonly property string panelCols: String(setting("cols", "NGLMTC"))
  readonly property string barStyle: String(setting("style", "blocks")).toLowerCase() === "text" ? "text" : "blocks"
  readonly property int pollMs: Math.max(1000, Number(setting("interval", 5)) * 1000)
  readonly property bool opened: panelLoader.item ? panelLoader.item.opened === true : false

  readonly property int segmentCount: 5
  readonly property int gaugeWidth: Math.max(5, Math.round(root.barSize * 0.27))
  readonly property real gaugeHeight: Math.max(root.segmentCount, root.barSize - Style.space(8))
  readonly property int gaugeGap: Math.max(2, Style.space(4))
  readonly property int segmentGap: Math.max(1, Style.space(1))
  readonly property real segmentHeight: (root.gaugeHeight - (root.segmentCount - 1) * root.segmentGap) / root.segmentCount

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
    var head = String(col.head || col.id)
    if (root.lastError !== "" || !root.payload) return head + " ·"
    return head + " " + valueText(col)
  }

  function gaugeFraction(col) {
    if (!col || root.lastError !== "") return 0
    var state = String(col.state || "blank")
    if (state === "no_sensor" || state === "blank") return 0
    if (state === "no_reply") return 1
    if (isPercent(col.id)) {
      if (col.value === null || col.value === undefined) return 0
      return Math.max(0, Math.min(1, Number(col.value) / 100))
    }
    if (state === "critical") return 1
    if (state === "warning") return 0.66
    return 0.33
  }

  function gaugeFilled(col) {
    return Math.max(0, Math.min(root.segmentCount, Math.round(gaugeFraction(col) * root.segmentCount)))
  }

  function stateColor(state) {
    if (state === "critical" || state === "no_reply") return Commons.Color.urgent
    if (state === "warning") return Commons.Color.warning
    if (state === "no_sensor" || state === "blank") return Commons.Color.muted
    return Commons.Color.accent
  }

  function gaugeColor(col) {
    if (root.lastError !== "") return Commons.Color.urgent
    if (!col) return Commons.Color.muted
    return stateColor(String(col.state || "blank"))
  }

  function gaugeTrack(col) {
    var c = root.lastError !== "" ? Commons.Color.urgent : Commons.Color.foreground
    return Qt.rgba(c.r, c.g, c.b, root.lastError !== "" ? 0.30 : 0.18)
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

  Loader {
    id: barContent
    active: true
    sourceComponent: root.barStyle === "blocks" ? gaugeRow : textRow
  }

  Component {
    id: gaugeRow

    Row {
      spacing: root.gaugeGap

      Repeater {
        model: root.barRows
        delegate: WidgetButton {
          id: gauge
          required property var modelData
          readonly property int filled: root.gaugeFilled(modelData)

          bar: root.bar
          text: ""
          hasVisualContent: true
          keepSpace: true
          fixedWidth: root.gaugeWidth
          fixedHeight: root.barSize
          tooltipText: root.itemTooltip(modelData)
          onPressed: function(button) {
            if (button === Qt.LeftButton) root.togglePanel()
          }

          Item {
            anchors.centerIn: parent
            z: -1
            width: root.gaugeWidth
            height: root.gaugeHeight

            Column {
              anchors.fill: parent
              spacing: root.segmentGap

              Repeater {
                model: root.segmentCount
                delegate: Rectangle {
                  width: parent.width
                  height: root.segmentHeight
                  radius: Math.min(root.segmentHeight / 2, 1.5)
                  color: index >= root.segmentCount - gauge.filled
                    ? root.gaugeColor(gauge.modelData)
                    : root.gaugeTrack(gauge.modelData)
                }
              }
            }
          }
        }
      }
    }
  }

  Component {
    id: textRow

    Row {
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
          }
        }
      }
    }
  }

  implicitWidth: barContent.item ? Math.max(1, barContent.item.childrenRect.width) : 1
  implicitHeight: barContent.item ? Math.max(1, barContent.item.childrenRect.height) : 1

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
