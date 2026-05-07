import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Widgets

// PlaybackControls — prev/play-pause/next button row, visible only when player active
// Input: isPlaying, canGoPrev, canGoNext, hasPlayer (bool)

Item {
  id: root
  required property bool isPlaying
  required property bool canGoPrev
  required property bool canGoNext
  required property bool hasPlayer
  signal prevRequested()
  signal playPauseRequested()
  signal nextRequested()
  implicitWidth: 250
  implicitHeight: 44
  visible: root.hasPlayer

  RowLayout {
    anchors.centerIn: parent
    spacing: Style.marginS

    Rectangle {
      Layout.preferredWidth: 36
      Layout.preferredHeight: 36
      radius: 18
      color: "transparent"
      enabled: root.canGoPrev
      opacity: root.canGoPrev ? 1.0 : 0.35
      Text { anchors.centerIn: parent; text: "‹"; color: Color.mOnSurface; font.pixelSize: 28; font.bold: true }
      Behavior on opacity {
        NumberAnimation {
          duration: Style.animationSlow
          easing.type: Easing.InOutQuad
        }
      }
      MouseArea { anchors.fill: parent; enabled: root.canGoPrev; cursorShape: Qt.PointingHandCursor; onClicked: root.prevRequested() }
    }
    Rectangle {
      Layout.preferredWidth: 42
      Layout.preferredHeight: 42
      radius: 21
      color: Color.mPrimary
      Text { anchors.centerIn: parent; text: root.isPlaying ? "Ⅱ" : "▶"; color: Color.mOnPrimary; font.pixelSize: 18; font.bold: true }
      MouseArea { anchors.fill: parent; cursorShape: Qt.PointingHandCursor; onClicked: root.playPauseRequested() }
    }
    Rectangle {
      Layout.preferredWidth: 36
      Layout.preferredHeight: 36
      radius: 18
      color: "transparent"
      enabled: root.canGoNext
      opacity: root.canGoNext ? 1.0 : 0.35
      Text { anchors.centerIn: parent; text: "›"; color: Color.mOnSurface; font.pixelSize: 28; font.bold: true }
      Behavior on opacity {
        NumberAnimation {
          duration: Style.animationSlow
          easing.type: Easing.InOutQuad
        }
      }
      MouseArea { anchors.fill: parent; enabled: root.canGoNext; cursorShape: Qt.PointingHandCursor; onClicked: root.nextRequested() }
    }
  }
}
