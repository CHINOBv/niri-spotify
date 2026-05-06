import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import qs.Commons
import qs.Services.Media
import qs.Widgets
import qs.Modules.DesktopWidgets

DraggableDesktopWidget {
    id: root

    required property var pluginApi

    defaultY: 200

    // ── Dynamic sizing: compact = narrower ────────────────────────────────
    readonly property bool isCompact: viewModel.sizePreset === "compact"

    implicitWidth: Math.round((isCompact ? 280 : 400) * widgetScale)
    implicitHeight: Math.round((isCompact ? 72 : 220) * widgetScale)
    width: implicitWidth
    height: implicitHeight

    // ── IPC Client ────────────────────────────────────────────────────
    IpcClient {
        id: ipcClient
    }

    // ── ViewModel — single QtObject exposing all reactive properties ────
    WidgetViewModel {
        id: viewModel
        pluginApi: root.pluginApi
        ipcClient: ipcClient
    }
    
    // ── Search ViewModel ───────────────────────────────────────────────
    SearchViewModel {
        id: searchViewModel
        ipcClient: ipcClient
    }
    
    // ── Search View (overlay) ──────────────────────────────────────────
    SearchView {
        id: searchView
        visible: false
        viewModel: searchViewModel
        pluginApi: root.pluginApi
        anchors.centerIn: parent
        z: 100
    }

  // ── Initial fade-in + idle/empty hide animations ─────────────────────
  property bool _ready: false
  Component.onCompleted: _ready = true

  property bool _hideRequested: false

  // Idle hide timer — triggers after 2s of no playback (spec R10, design S4)
  Timer {
    id: idleTimer
    interval: 2000
    running: _ready && !viewModel.isPlaying && viewModel.hideMode === "idle" && viewModel.hasPlayer
    onTriggered: _hideRequested = true
    // When timer stops running (playback resumed, mode changed), clear hide
    onRunningChanged: if (!running) _hideRequested = false
  }

  // Effective visibility: combines initial state, idle/empty hide, and widget opacity
  readonly property real _effectiveOpacity: {
    if (!_ready) return 0.0
    if (viewModel.hideMode === "empty" && !viewModel.hasPlayer) return 0.0
    if (viewModel.hideMode === "idle" && _hideRequested) return 0.0
    return viewModel.widgetOpacity * 0.85  // 85% base opacity per design
  }

  // ── Drop shadow layer (spec 4.3) — darker rectangle offset beneath ──
  Rectangle {
    x: 2; y: 2
    width: parent.width
    height: parent.height
    radius: Style.radiusL
    color: Qt.rgba(0, 0, 0, 0.22)
    opacity: root._effectiveOpacity
    Behavior on opacity {
      NumberAnimation {
        duration: Style.animationSlow
        easing.type: Easing.OutCubic
      }
    }
  }

  // ── Widget background (NBox-style with opacity control) ──────────────
  Rectangle {
    anchors.fill: parent
    radius: Style.radiusL
    color: Color.mSurface
    opacity: root._effectiveOpacity
    border.width: 1
    border.color: Qt.rgba(Color.mOnSurfaceVariant.r, Color.mOnSurfaceVariant.g, Color.mOnSurfaceVariant.b, 0.15)

    Behavior on opacity {
      NumberAnimation {
        duration: Style.animationSlow  // ~300ms fade transitions
        easing.type: Easing.OutCubic
      }
    }
  }

  // ── Main layout — Row in full mode, Row (art + control only) in compact ──
  RowLayout {
    anchors.fill: parent
    anchors.margins: Style.marginM  // ~14px padding

    // ── Album art + visualizer container ───────────────────────────────
    Item {
      Layout.alignment: Qt.AlignVCenter
      Layout.preferredWidth: isCompact ? 48 : 120
      Layout.preferredHeight: isCompact ? 48 : 120

      // Visualizer background (spec R8, S6) — active in full + playing + toggle on
      SpectrumBars {
        anchors.centerIn: parent
        width: parent.width
        height: parent.height
        active: !isCompact && viewModel.isPlaying && viewModel.showVisualizer
        barValues: viewModel.spectrumValues || []
      }

      AlbumArtPanel {
        anchors.centerIn: parent
        width: parent.width
        height: parent.height
        artUrl: viewModel.artUrl
        hasTrack: viewModel.hasTrack
      }
    }

    // ── Right-side stack: metadata + progress + controls ────────────────
    ColumnLayout {
      Layout.fillWidth: true
      Layout.alignment: Qt.AlignVCenter
      spacing: Style.marginS
      visible: !isCompact  // hidden in compact mode (spec R9)

      // Metadata
      TrackInfoPanel {
        id: trackInfo
        Layout.fillWidth: true
        Layout.preferredHeight: Style.fontSizeL + Style.fontSizeM + Style.fontSizeS + Style.marginXS * 2 + 4
        displayedTitle: viewModel.displayedTitle
        displayedArtist: viewModel.displayedArtist
        displayedAlbum: viewModel.displayedAlbum
        hasTrack: viewModel.hasTrack
      }

      // Progress bar
      TrackProgressBar {
        id: progress
        Layout.fillWidth: true
        Layout.preferredHeight: Style.fontSizeXS + 4 + 4 + 8  // slider + labels
        progressFraction: viewModel.progressFraction
        formattedPosition: viewModel.formattedPosition
        formattedLength: viewModel.formattedLength
        canSeek: viewModel.canSeek
        onSeekRequested: function(fraction) {
          MediaService.seekByRatio(fraction)
        }
      }

                    // Playback controls
                    PlaybackControls {
                        id: controls
                        Layout.fillWidth: true
                        Layout.preferredHeight: 44
                        isPlaying: viewModel.isPlaying
                        canGoPrev: viewModel.canGoPrev
                        canGoNext: viewModel.canGoNext
                        hasPlayer: viewModel.hasPlayer
                        onPrevRequested: viewModel.previous()
                        onPlayPauseRequested: viewModel.playPause()
                        onNextRequested: viewModel.next()
                    }
                    
                    // Search button (full mode only)
                    NIconButton {
                        id: searchButton
                        icon: "search"
                        visible: !isCompact
                        enabled: viewModel.daemonAvailable
                        Layout.fillWidth: true
                        Layout.preferredHeight: 44
                        Layout.alignment: Qt.AlignHCenter
                        colorBg: Color.mSecondary
                        onClicked: searchView.visible = true
                        
                        // Show tooltip if daemon not available
                        ToolTip.text: viewModel.daemonAvailable ? "Search Spotify" : "Daemon not running"
                        ToolTip.visible: !hovered && !viewModel.daemonAvailable
                        ToolTip.delay: 500
                    }
                }

                // ── Compact mode: just play/pause button next to album art ──────────
                NIconButton {
                    icon: viewModel.isPlaying ? "pause" : "play_arrow"
                    visible: isCompact
                    enabled: viewModel.hasPlayer
                    Layout.alignment: Qt.AlignVCenter
                    Layout.leftMargin: Style.marginS
                    onClicked: viewModel.playPause()
                }
                    
                // Compact mode search button
                NIconButton {
                    icon: "search"
                    visible: isCompact
                    enabled: viewModel.daemonAvailable
                    Layout.alignment: Qt.AlignVCenter
                    Layout.leftMargin: Style.marginS
                    onClicked: searchView.visible = true
                    
                    ToolTip.text: viewModel.daemonAvailable ? "Search" : "Daemon not running"
                    ToolTip.visible: !hovered && !viewModel.daemonAvailable
                    ToolTip.delay: 500
                }
  }
}
