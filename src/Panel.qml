import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import Quickshell
import qs.Commons
import qs.Widgets
import "qml"

Item {
  id: root

  property var pluginApi: null
  property ShellScreen screen
  readonly property var geometryPlaceholder: panelContainer
  readonly property bool allowAttach: true
  property real contentPreferredWidth: Math.round(520 * Style.uiScaleRatio)
  property real contentPreferredHeight: Math.round(420 * Style.uiScaleRatio)

  IpcClient { id: ipcClient }
  SearchViewModel { id: searchViewModel; ipcClient: ipcClient }

  Rectangle {
    id: panelContainer
    anchors.fill: parent
    color: "transparent"

    SearchView {
      anchors.fill: parent
      anchors.margins: Style.marginM
      visible: true
      viewModel: searchViewModel
      pluginApi: root.pluginApi
      onCloseRequested: root.pluginApi.closePanel(root.pluginApi.panelOpenScreen)
    }
  }
}
