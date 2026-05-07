import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.Commons
import qs.Widgets

// TrackProgressBar — slider bound to progressFraction, m:ss labels, emits seekRequested
// Input: progressFraction (real), formattedPosition, formattedLength (string), canSeek (bool)

Item {
  id: root
  required property real progressFraction
  required property string formattedPosition
  required property string formattedLength
  required property bool canSeek
  signal seekRequested(real fraction)
  implicitWidth: 250
  implicitHeight: childrenRect.height
  visible: root.formattedLength !== "0:00"  // Hide for zero-length tracks (livestreams) per spec R6

  ColumnLayout {
    anchors.fill: parent
    spacing: 0

    Slider {
      id: seekSlider
      Layout.fillWidth: true
      from: 0.0; to: 1.0; stepSize: 0.001
      value: pressed ? value : root.progressFraction
      enabled: root.canSeek && root.formattedLength !== "0:00"
      live: false
      handle: Rectangle {
        x: seekSlider.leftPadding + seekSlider.visualPosition * (seekSlider.availableWidth - width)
        y: seekSlider.topPadding + seekSlider.availableHeight / 2 - height / 2
        width: 14
        height: 14
        radius: 7
        color: Color.mPrimary
        opacity: seekSlider.enabled ? 1.0 : 0.35
      }

      background: Item {
        implicitHeight: 4
        // Unfilled track
        Rectangle {
          anchors.fill: parent
          radius: 2
          color: Color.mSurfaceVariant
        }
        // Filled portion — uses visualPosition for proportional width
        Rectangle {
          width: seekSlider.visualPosition * parent.width
          height: parent.height
          radius: 2
          color: Color.mPrimary
        }
      }
      onPressedChanged: {
        if (!pressed) root.seekRequested(seekSlider.value)
      }
    }

    RowLayout {
      Layout.fillWidth: true
      NText { text: root.formattedPosition; font.pixelSize: Style.fontSizeXS; color: Color.mOnSurfaceVariant; Layout.alignment: Qt.AlignLeft }
      Item { Layout.fillWidth: true }
      NText { text: root.formattedLength; font.pixelSize: Style.fontSizeXS; color: Color.mOnSurfaceVariant; Layout.alignment: Qt.AlignRight }
    }
  }
}
