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
    // Use MPRIS as primary source, daemon state only for search/play operations
    readonly property bool hasPlayer: MediaService.currentPlayer !== null
    readonly property bool hasTrack: hasPlayer && !!(MediaService.trackTitle || MediaService.trackArtist)

    // ── Displayed metadata (MPRIS primary source) ────────────────────
    readonly property string displayedTitle: {
        if (!hasPlayer) return "ncspot not running"
        if (!hasTrack) return "Nothing playing"
        
        // Use MPRIS as primary source
        return MediaService.trackTitle || "Unknown Title"
    }
    readonly property string displayedArtist: {
        if (!hasTrack) return ""
        
        // Use MPRIS as primary source
        return MediaService.trackArtist || "Unknown Artist"
    }
    readonly property string displayedAlbum: {
        if (!hasTrack) return ""
        
        // Use MPRIS as primary source
        return MediaService.trackAlbum || ""
    }

    // ── Album art ──────────────────────────────────────────────────────
    readonly property string artUrl: {
        if (!hasTrack) return ""
        
        // Use MPRIS as primary source
        return MediaService.trackArtUrl || ""
    }

    // ── Spectrum data for visualizer (placeholder until SpectrumService binding) ──
    readonly property var spectrumValues: {
        var empty = []
        for (var i = 0; i < 16; i++) empty.push(0.0)
        return empty
    }

    // ── Progress ───────────────────────────────────────────────────────
    property real optimisticPositionSeconds: -1
    property real optimisticLengthSeconds: 0

    Timer {
        id: clearOptimisticPositionTimer
        interval: 3000
        repeat: false
        onTriggered: root.optimisticPositionSeconds = -1
    }

    readonly property real progressFraction: {
        var len = MediaService.trackLength
        if (!len || len <= 0 || !isFinite(len)) return 0.0
        var position = root.optimisticPositionSeconds >= 0 ? root.optimisticPositionSeconds : MediaService.currentPosition
        return Math.min(1.0, Math.max(0.0, position / len))
    }
    readonly property string formattedPosition: {
        if (root.optimisticPositionSeconds >= 0) return root._formatTime(root.optimisticPositionSeconds * 1000)
        return MediaService.positionString
    }
    readonly property string formattedLength: {
        // Use MPRIS as primary source
        return MediaService.lengthString
    }

    // ── Playback state ─────────────────────────────────────────────────
    // Use MPRIS as primary source
    readonly property bool isPlaying: {
        return hasPlayer && MediaService.isPlaying
    }
    readonly property bool canGoPrev: {
        return hasTrack
    }
    readonly property bool canGoNext: {
        return hasTrack
    }
    readonly property bool canSeek: {
        return hasTrack && MediaService.trackLength > 0
    }

    // Playback control methods
    function playPause() {
        if (!root.hasPlayer) return false
        return root.isPlaying ? root.ipcClient.pause() : root.ipcClient.resume()
    }
    
    function next() {
        return root.ipcClient.next()
    }
    
    function previous() {
        return root.ipcClient.previous()
    }
    
    function seek(fraction) {
        if (!root.hasPlayer || !root.canSeek || !isFinite(fraction)) return false
        var len = MediaService.trackLength
        if (!len || len <= 0 || !isFinite(len)) return false
        // Noctalia MediaService exposes trackLength in seconds; daemon expects ms.
        var clampedFraction = Math.max(0.0, Math.min(1.0, fraction))
        var targetSeconds = len * clampedFraction
        root.optimisticLengthSeconds = len
        root.optimisticPositionSeconds = targetSeconds
        clearOptimisticPositionTimer.restart()
        return root.ipcClient.seek(Math.round(targetSeconds * 1000))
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
