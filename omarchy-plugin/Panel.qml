import QtQuick
import Quickshell.Io
import qs.Commons
import qs.Ui

Item {
  id: root
  property var bar: null
  property var anchorItem: null
  property var hostWidget: null
  property var manifest: null
  property bool opened: false
  property var rows: []
  property string error: ""

  readonly property string columns: "NGCMTUS"
  readonly property int panelWidth: 620
  readonly property int panelHeight: Math.min(640, 150 + Math.min(rows.length, 12) * 30)

  function open(payloadJson) {
    root.opened = true
    root.refresh()
  }

  function close() {
    root.opened = false
    probe.running = false
  }

  function toggle() {
    if (root.opened) root.close()
    else root.open("{}")
  }

  function dismiss() {
    root.close()
  }

  function refresh() {
    if (probe.running) return
    probe.running = true
  }

  function apply(raw) {
    try {
      var data = JSON.parse(String(raw || "").trim())
      if (!data || !Array.isArray(data.columns)) throw new Error("unexpected JSON")
      root.rows = data.columns
      root.error = ""
    } catch (e) {
      root.error = "lmon returned invalid JSON"
    }
  }

  function stateColor(state) {
    if (state === "critical" || state === "no_reply") return "#ff6b6b"
    if (state === "warning") return "#ffd166"
    if (state === "no_sensor") return "#7f9185"
    return "#7ee787"
  }

  function valueText(value) {
    return value === null || value === undefined ? "—" : String(value)
  }

  function openTerminal() {
    Util.execArgv(["omarchy-launch-floating-terminal-with-presentation", "lmon"])
    root.dismiss()
  }

  Timer {
    interval: 3000
    running: root.opened
    repeat: true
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
      if (exitCode !== 0) root.error = "lmon exited with " + String(exitCode)
    }
  }

  KeyboardPanel {
    id: popup
    anchorItem: root.anchorItem
    bar: root.bar
    owner: root.hostWidget || root
    open: root.opened
    contentWidth: root.panelWidth
    contentHeight: root.panelHeight

    Rectangle {
      width: parent.width
      height: parent.height
    color: "#111713"
    border.color: "#243027"
    border.width: 1
    radius: 12

    Text {
      x: 20; y: 16
      text: "lmon — system pulse"
      color: "#d9e6dc"
      font.pixelSize: 18
      font.bold: true
    }
    Text {
      x: 20; y: 42
      text: root.error !== "" ? root.error : "lmon --once --json"
      color: root.error !== "" ? "#ff6b6b" : "#7f9185"
      font.pixelSize: 12
    }
    Text {
      anchors.right: parent.right
      anchors.rightMargin: 20
      y: 16
      text: "✕"
      color: "#7f9185"
      font.pixelSize: 18
      MouseArea { anchors.fill: parent; onClicked: root.dismiss() }
    }

    Column {
      x: 20; y: 72; spacing: 4
      width: parent.width - 40
      Repeater {
        model: root.rows
        delegate: Rectangle {
          width: parent.width
          height: 28
          color: "transparent"
          Text {
            x: 0; y: 4; width: 220
            text: String(modelData.head || modelData.id || "")
            color: "#d9e6dc"
            elide: Text.ElideRight
            font.pixelSize: 14
          }
          Text {
            x: 230; y: 4; width: 180; horizontalAlignment: Text.AlignRight
            text: root.valueText(modelData.value)
            color: root.stateColor(String(modelData.state || "ok"))
            font.pixelSize: 14
            font.bold: true
          }
          Text {
            x: 420; y: 4; width: 140
            text: String(modelData.state || "")
            color: root.stateColor(String(modelData.state || "ok"))
            font.pixelSize: 12
          }
        }
      }
    }

    Rectangle {
      anchors.left: parent.left
      anchors.bottom: parent.bottom
      anchors.margins: 20
      width: 180; height: 30; radius: 6
      color: "#243027"
      Text { anchors.centerIn: parent; text: "Open lmon TUI"; color: "#7ee787"; font.pixelSize: 13 }
      MouseArea { anchors.fill: parent; onClicked: root.openTerminal() }
    }
    Text {
      anchors.right: parent.right
      anchors.rightMargin: 20
      anchors.bottom: parent.bottom
      anchors.bottomMargin: 26
      text: "Settings: cols / interval"
      color: "#7f9185"
      font.pixelSize: 11
    }
  }
}
}
