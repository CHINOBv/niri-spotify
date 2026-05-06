import QtQuick
import qs.Commons
import qs.Widgets

// AlbumArtPanel — album art with fallback disc icon + hover glow
// Input: artUrl (string), hasTrack (bool)

Item {
  id: root
  required property string artUrl
  required property bool hasTrack
  implicitWidth: 120
  implicitHeight: 120
  clip: true

  Image {
    id: artImage
    anchors.fill: parent
    asynchronous: true
    fillMode: Image.PreserveAspectCrop
    source: root.artUrl
    visible: root.hasTrack && root.artUrl !== "" && !_loadTimedOut && status !== Image.Error
    Behavior on opacity { NumberAnimation { duration: Style.animationSlow; easing.type: Easing.OutCubic } }

    // Load timeout — if Image hasn't reached Ready within 5s, fall back to icon
    property bool _loadTimedOut: false
    onStatusChanged: {
      if (status === Image.Ready) {
        loadTimer.running = false
        _loadTimedOut = false
      }
    }
    onSourceChanged: _loadTimedOut = false
  }

  // Timer: 5s timeout for artUrl load
  Timer {
    id: loadTimer
    interval: 5000
    running: root.hasTrack && root.artUrl !== "" && artImage.status !== Image.Ready && !artImage._loadTimedOut
    onTriggered: {
      artImage._loadTimedOut = true
      loadTimer.running = false
    }
  }

  NIcon {
    anchors.centerIn: parent
    width: parent.width * 0.5; height: parent.height * 0.5
    icon: "disc"
    color: Color.mOnSurfaceVariant
    opacity: 0.4
    visible: !root.hasTrack || root.artUrl === "" || artImage._loadTimedOut || artImage.status === Image.Error
  }

  MouseArea {
    id: hoverArea
    anchors.fill: parent
    hoverEnabled: true
    cursorShape: Qt.PointingHandCursor
  }

  Rectangle {
    anchors.fill: parent
    radius: width / 8
    color: "transparent"
    border.width: 1
    border.color: Color.mPrimary
    opacity: hoverArea.containsMouse ? 0.25 : 0.0
    Behavior on opacity { NumberAnimation { duration: 200; easing.type: Easing.OutCubic } }
  }
}
