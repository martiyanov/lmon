import QtQuick
import qs.Commons
import qs.Commons as Commons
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

  readonly property int panelWidth: Style.space(360)
  readonly property int panelPad: Style.spacing.popupPadding
  readonly property int cellGap: Style.spacing.sm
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
    var parts = String(raw || "").toUpperCase().replace(/[^A-Z0-9]+/g, "")
    var out = []
    for (var i = 0; i < parts.length; i++) out.push(parts.charAt(i))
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
    if (state === "critical" || state === "no_reply") return Commons.Color.urgent
    if (state === "warning") return Commons.Color.warning
    if (state === "no_sensor" || state === "blank") return Commons.Color.muted
    return Commons.Color.accent
  }

  function tint(color, alpha) {
    return Qt.rgba(color.r, color.g, color.b, alpha)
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
              color: Commons.Color.popups.text
              font.family: Style.font.family
              font.pixelSize: Style.font.body
              font.letterSpacing: 1
            }

            Text {
              anchors.right: parent.right
              anchors.verticalCenter: parent.verticalCenter
              text: "×"
              color: root.tint(Commons.Color.popups.text, 0.55)
              font.family: Style.font.family
              font.pixelSize: Style.font.title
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
            color: root.tint(Commons.Color.popups.text, 0.14)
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
                    color: root.tint(Commons.Color.popups.text, 0.55)
                    font.family: Style.font.family
                    font.pixelSize: Style.font.caption
                    elide: Text.ElideRight
                  }

                  Text {
                    width: parent.width
                    horizontalAlignment: Text.AlignHCenter
                    text: root.valueText(modelData)
                    color: root.stateColor(String(modelData.state || "blank"))
                    font.family: Style.font.family
                    font.pixelSize: Style.font.title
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
            color: root.error !== "" ? root.stateColor("critical") : Commons.Color.muted
            font.family: Style.font.family
            font.pixelSize: Style.font.bodySmall
            wrapMode: Text.Wrap
          }

          Item {
            width: parent.width
            height: Style.spacing.controlHeight

            Rectangle {
              id: tuiButton
              anchors.left: parent.left
              anchors.verticalCenter: parent.verticalCenter
              height: parent.height
              width: tuiLabel.implicitWidth + Style.spacing.controlPaddingX * 2
              radius: Math.min(Style.cornerRadius, Style.space(6))
              color: root.tint(Commons.Color.accent, tuiHover.containsMouse ? 0.22 : 0.10)
              border.width: 1
              border.color: root.tint(Commons.Color.accent, 0.55)

              Text {
                id: tuiLabel
                anchors.centerIn: parent
                text: "lmon →"
                color: Commons.Color.accent
                font.family: Style.font.family
                font.pixelSize: Style.font.bodySmall
              }

              MouseArea {
                id: tuiHover
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: root.openTerminal()
              }
            }
          }
        }
      }
    }
  }
}
