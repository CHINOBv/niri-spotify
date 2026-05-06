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

    NIconButton {
      icon: "skip_previous"
      enabled: root.canGoPrev
      opacity: root.canGoPrev ? 1.0 : 0.0
      Behavior on opacity {
        NumberAnimation {
          duration: Style.animationSlow
          easing.type: Easing.InOutQuad
        }
      }
      onClicked: root.prevRequested()
    }
    NIconButton {
      icon: root.isPlaying ? "pause" : "play_arrow"
      onClicked: root.playPauseRequested()
      colorBg: Color.mPrimary
    }
    NIconButton {
      icon: "skip_next"
      enabled: root.canGoNext
      opacity: root.canGoNext ? 1.0 : 0.0
      Behavior on opacity {
        NumberAnimation {
          duration: Style.animationSlow
          easing.type: Easing.InOutQuad
        }
      }
      onClicked: root.nextRequested()
    }
  }
}
