import QtQuick
import qs.Services.Media

Item {
    id: root

    required property var pluginApi
    required property var ipcClient

    // ── Settings (with manifest defaults as fallback) ──────────────────
    readonly property var _defaults: pluginApi && pluginApi.manifest && pluginApi.manifest.metadata && pluginApi.manifest.metadata.defaultSettings ? pluginApi.manifest.metadata.defaultSettings : {}
    readonly property var _settings: pluginApi && pluginApi.pluginSettings ? pluginApi.pluginSettings : {}

    readonly property string hideMode:
        _settings.hideMode !== undefined ? _settings.hideMode : (_defaults.hideMode !== undefined ? _defaults.hideMode : "idle")
    readonly property real widgetOpacity:
        (_settings.opacity !== undefined ? _settings.opacity : (_defaults.opacity !== undefined ? _defaults.opacity : 1.0))
    readonly property string sizePreset:
        _settings.sizePreset !== undefined ? _settings.sizePreset : (_defaults.sizePreset !== undefined ? _defaults.sizePreset : "full")
    readonly property bool showVisualizer:
        (_settings.showVisualizer !== undefined ? _settings.showVisualizer : (_defaults.showVisualizer !== undefined ? _defaults.showVisualizer : true))

    // ── Daemon connection state ──────────────────────────────────────
    property bool daemonAvailable: false

    Timer {
        interval: 5000
        running: true
        repeat: true
        triggeredOnStart: true
        onTriggered: {
            var health = root.ipcClient.checkHealth()
            root.daemonAvailable = health !== null && health.daemon === "ok"
        }
    }

    // ── Player & track presence ────────────────────────────────────────
    // Display source stays MPRIS for now. The daemon currently owns search/playback initiation,
    // but does not yet provide a real PlayerStatePort-backed stream.
    readonly property bool hasPlayer: daemonAvailable || MediaService.currentPlayer !== null
    readonly property bool hasTrack: hasPlayer && !!(MediaService.trackTitle || MediaService.trackArtist)

    // ── Displayed metadata (fallback chains per spec R6) ───────────────
    readonly property string displayedTitle: {
        if (!hasPlayer) return "ncspot not running"
        if (!hasTrack) return "Nothing playing"
        return MediaService.trackTitle || "Unknown Title"
    }
    readonly property string displayedArtist: {
        if (!hasTrack) return ""
        return MediaService.trackArtist || "Unknown Artist"
    }
    readonly property string displayedAlbum: {
        if (!hasTrack) return ""
        return MediaService.trackAlbum || ""
    }

    // ── Album art ──────────────────────────────────────────────────────
    readonly property string artUrl: {
        return hasTrack ? (MediaService.trackArtUrl || "") : ""
    }

    // ── Spectrum data for visualizer (placeholder until SpectrumService binding) ──
    readonly property var spectrumValues: {
        var empty = []
        for (var i = 0; i < 16; i++) empty.push(0.0)
        return empty
    }

    // ── Progress ───────────────────────────────────────────────────────
    readonly property real progressFraction: {
        var len = MediaService.trackLength
        if (!len || len <= 0 || !isFinite(len)) return 0.0
        return Math.min(1.0, Math.max(0.0, MediaService.currentPosition / len))
    }
    readonly property string formattedPosition: {
        return MediaService.positionString
    }
    readonly property string formattedLength: {
        return MediaService.lengthString
    }

    // ── Playback state ─────────────────────────────────────────────────
    readonly property bool isPlaying: {
        return hasPlayer && MediaService.isPlaying
    }
    readonly property bool canGoPrev: {
        return hasPlayer && MediaService.canGoPrevious
    }
    readonly property bool canGoNext: {
        return hasPlayer && MediaService.canGoNext
    }
    readonly property bool canSeek: {
        return hasPlayer && MediaService.canSeek
    }

    // Playback control methods
    function playPause() {
        if (daemonAvailable) {
            if (root.isPlaying) {
                return root.ipcClient.pause()
            }
        }
        MediaService.playPause()
        return true
    }
    
    function next() {
        if (daemonAvailable) {
            return root.ipcClient.next()
        }
        MediaService.next()
        return true
    }
    
    function previous() {
        if (daemonAvailable) {
            return root.ipcClient.previous()
        }
        MediaService.previous()
        return true
    }
    
    function seek(fraction) {
        MediaService.seekByRatio(fraction)
        return true
    }

    // Time formatting helper
    function _formatTime(ms) {
        if (!ms || ms <= 0) return "0:00"
        
        var seconds = Math.floor(ms / 1000)
        var minutes = Math.floor(seconds / 60)
        seconds = seconds % 60
        
        return minutes + ":" + (seconds < 10 ? "0" : "") + seconds
    }
}
