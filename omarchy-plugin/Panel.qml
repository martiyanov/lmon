import QtQuick
import qs.Commons
import qs.Ui

Item {
  id: root
  property var bar: null
  property var anchorItem: null
  property var hostWidget: null
  property var manifest: null
  property bool opened: false
  property var payload: null
  property string error: ""
  property string columns: "NGLMTC"

  readonly property int panelWidth: 360
  readonly property int panelPad: 14
  readonly property int cellGap: 4
  readonly property var percentIds: ({ C: true, M: true, S: true, U: true, I: true, P: true, B: true, F: true })

  readonly property var rows: {
    var p = root.payload
    if (!p || !Array.isArray(p.columns)) return []
    var ids = tokens(root.columns)
    if (ids.length === 0) return p.columns
    var out = []
    for (var i = 0; i < ids.length; i++) {
      for (var j = 0; j < p.columns.length; j++) {
        if (String(p.columns[j].id).toUpperCase() === String(ids[i]).toUpperCase()) {
          out.push(p.columns[j])
          break
        }
      }
    }
    return out
  }

  readonly property int perRow: Math.max(1, Math.min(6, Math.max(1, rows.length)))
  readonly property real cellWidth: Math.max(30, Math.floor((panelWidth - panelPad * 2 - (perRow - 1) * cellGap) / perRow))

  function tokens(raw) {
    var parts = String(raw || "").split(/[,\s+]+/)
    var out = []
    for (var i = 0; i < parts.length; i++) {
      if (parts[i] !== "") out.push(parts[i])
    }
    return out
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

  function stateColor(state) {
    if (state === "critical" || state === "no_reply") {
      return root.bar && root.bar.urgent ? root.bar.urgent : "#ff6b6b"
    }
    if (state === "warning") return "#ffd166"
    if (state === "no_sensor" || state === "blank") return "#7f9185"
    return "#7ee787"
  }

  function open(payloadJson) {
    root.opened = true
    if (root.hostWidget && typeof root.hostWidget.refresh === "function") root.hostWidget.refresh()
  }

  function close() {
    root.opened = false
  }

  function toggle() {
    if (root.opened) root.close()
    else root.open("{}")
  }

  function dismiss() {
    root.close()
  }

  function openTerminal() {
    Util.execArgv(["omarchy-launch-floating-terminal-with-presentation", "lmon"])
    root.close()
  }

  KeyboardPanel {
    id: popup
    anchorItem: root.anchorItem
    bar: root.bar
    owner: root.hostWidget || root
    open: root.opened
    contentWidth: popup.fittedContentWidth(root.panelWidth)
    contentHeight: popup.fittedContentHeight(popup.loadedContentHeight)
    focusTarget: popup.loadedContent

    content: Component {
      Item {
        id: body
        implicitWidth: root.panelWidth
        implicitHeight: contentColumn.implicitHeight + root.panelPad * 2
        focus: true

        Keys.onEscapePressed: root.close()
        Keys.onReturnPressed: root.openTerminal()

        Column {
          id: contentColumn
          x: root.panelPad
          y: root.panelPad
          width: root.panelWidth - root.panelPad * 2
          spacing: 7

          Item {
            width: parent.width
            height: 18

            Text {
              anchors.left: parent.left
              anchors.verticalCenter: parent.verticalCenter
              text: "lmon"
              color: "#9fb4a5"
              font.family: "monospace"
              font.pixelSize: 12
              font.letterSpacing: 1
            }

            Text {
              anchors.right: parent.right
              anchors.verticalCenter: parent.verticalCenter
              text: "✕"
              color: "#7f9185"
              font.pixelSize: 15
              MouseArea {
                anchors.fill: parent
                cursorShape: Qt.PointingHandCursor
                onClicked: root.close()
              }
            }
          }

          Rectangle {
            width: parent.width
            height: 1
            color: "#243027"
          }

          Flow {
            id: metricsFlow
            width: parent.width
            spacing: root.cellGap

            Repeater {
              model: root.rows
              delegate: Item {
                required property var modelData
                width: root.cellWidth
                height: 41

                Column {
                  width: parent.width
                  spacing: 1

                  Text {
                    width: parent.width
                    horizontalAlignment: Text.AlignHCenter
                    text: String(modelData.head || modelData.id || "")
                    color: "#7f9185"
                    font.family: "monospace"
                    font.pixelSize: 9
                    elide: Text.ElideRight
                  }

                  Text {
                    width: parent.width
                    horizontalAlignment: Text.AlignHCenter
                    text: root.valueText(modelData)
                    color: root.stateColor(String(modelData.state || "blank"))
                    font.family: "monospace"
                    font.pixelSize: 16
                    font.bold: true
                  }
                }
              }
            }
          }

          Text {
            visible: root.rows.length === 0
            width: parent.width
            text: root.error !== "" ? "lmon: " + root.error : "lmon: waiting for sample"
            color: root.error !== "" ? root.stateColor("critical") : "#7f9185"
            font.family: "monospace"
            font.pixelSize: 11
            wrapMode: Text.Wrap
          }

          Item {
            width: parent.width
            height: 26

            Rectangle {
              id: tuiButton
              anchors.left: parent.left
              anchors.verticalCenter: parent.verticalCenter
              height: parent.height
              width: tuiLabel.implicitWidth + 18
              radius: 4
              color: "#18251d"
              border.color: "#2a4031"

              Text {
                id: tuiLabel
                anchors.centerIn: parent
                text: "Open lmon TUI"
                color: "#7ee787"
                font.family: "monospace"
                font.pixelSize: 11
              }

              MouseArea {
                anchors.fill: parent
                cursorShape: Qt.PointingHandCursor
                onClicked: root.openTerminal()
              }
            }

            Text {
              anchors.right: parent.right
              anchors.verticalCenter: parent.verticalCenter
              text: "Enter"
              color: "#6f8377"
              font.family: "monospace"
              font.pixelSize: 9
            }
          }

          TextEdit {
            width: parent.width
            height: contentHeight
            text: "Configure: omarchy bar set io.github.martiyanov.lmon style blocks"
            readOnly: true
            selectByMouse: true
            wrapMode: TextEdit.WrapAnywhere
            color: "#7f9185"
            selectionColor: "#355b43"
            selectedTextColor: "#d9e6dc"
            font.family: "monospace"
            font.pixelSize: 9
          }
        }
      }
    }
  }
}
