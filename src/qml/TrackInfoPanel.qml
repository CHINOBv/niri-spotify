import QtQuick
import QtQuick.Layouts
import qs.Commons
import qs.Widgets

// TrackInfoPanel — title/artist/album vertical stack, elide on overflow
// Input: displayedTitle, displayedArtist, displayedAlbum (string), hasTrack (bool)

Item {
  id: root
  required property string displayedTitle
  required property string displayedArtist
  required property string displayedAlbum
  required property bool hasTrack
  implicitWidth: 250
  implicitHeight: childrenRect.height

  ColumnLayout {
    anchors.fill: parent
    spacing: Style.marginXS

    NText {
      id: titleText
      Layout.fillWidth: true
      text: root.displayedTitle
      font.pixelSize: Style.fontSizeL
      font.weight: Font.Bold
      color: Color.mOnSurface
      elide: Text.ElideRight
      maximumLineCount: 1
      visible: root.hasTrack || root.displayedTitle !== ""
    }

    NText {
      id: artistText
      Layout.fillWidth: true
      text: root.displayedArtist
      font.pixelSize: Style.fontSizeM
      color: Color.mSecondary
      elide: Text.ElideRight
      maximumLineCount: 1
      visible: text !== ""
    }

    NText {
      id: albumText
      Layout.fillWidth: true
      text: root.displayedAlbum
      font.pixelSize: Style.fontSizeS
      color: Color.mOnSurfaceVariant
      elide: Text.ElideRight
      maximumLineCount: 1
      visible: text !== ""
    }
  }
}
