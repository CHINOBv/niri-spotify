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
    property var daemonPlayerState: null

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

    // ── Player state polling ────────────────────────────────────────
    Timer {
        interval: 1000  // Poll every second for player state
        running: daemonAvailable
        repeat: true
        onTriggered: {
            var state = root.ipcClient.getPlayerState()
            if (state !== null) {
                root.daemonPlayerState = state
            }
        }
    }

    // ── Player & track presence ────────────────────────────────────────
    // Prefer daemon state when available, fall back to MPRIS
    readonly property bool hasPlayer: daemonAvailable || MediaService.currentPlayer !== null
    readonly property bool hasTrack: hasPlayer && (daemonPlayerState !== null ? daemonPlayerState.track !== null : !!(MediaService.trackTitle || MediaService.trackArtist))

    // ── Displayed metadata (fallback chains per spec R6) ───────────────
    // Prefer daemon state when available, fall back to MPRIS
    readonly property string displayedTitle: {
        if (!hasPlayer) return "ncspot not running"
        if (!hasTrack) return "Nothing playing"
        
        // Prefer daemon state
        if (daemonPlayerState !== null && daemonPlayerState.track !== null) {
            return daemonPlayerState.track.title || "Unknown Title"
        }
        return MediaService.trackTitle || "Unknown Title"
    }
    readonly property string displayedArtist: {
        if (!hasTrack) return ""
        
        // Prefer daemon state
        if (daemonPlayerState !== null && daemonPlayerState.track !== null && daemonPlayerState.track.artists !== null) {
            return daemonPlayerState.track.artists.map(function(a) { return a.name }).join(", ") || "Unknown Artist"
        }
        return MediaService.trackArtist || "Unknown Artist"
    }
    readonly property string displayedAlbum: {
        if (!hasTrack) return ""
        
        // Prefer daemon state
        if (daemonPlayerState !== null && daemonPlayerState.track !== null && daemonPlayerState.track.album !== null) {
            return daemonPlayerState.track.album.title || ""
        }
        return MediaService.trackAlbum || ""
    }

    // ── Album art ──────────────────────────────────────────────────────
    readonly property string artUrl: {
        if (!hasTrack) return ""
        
        // Prefer daemon state
        if (daemonPlayerState !== null && daemonPlayerState.track !== null && daemonPlayerState.track.album !== null) {
            return daemonPlayerState.track.album.art_url || ""
        }
        return MediaService.trackArtUrl || ""
    }

    // ── Spectrum data for visualizer (placeholder until SpectrumService binding) ──
    readonly property var spectrumValues: {
        var empty = []
        for (var i = 0; i < 16; i++) empty.push(0.0)
        return empty
    }

    // ── Progress ───────────────────────────────────────────────────────
    readonly property real progressFraction: {
        // Prefer daemon state
        if (daemonPlayerState !== null && daemonPlayerState.duration_ms > 0) {
            var position = daemonPlayerState.position_ms
            var duration = daemonPlayerState.duration_ms
            return Math.min(1.0, Math.max(0.0, position / duration))
        }
        
        var len = MediaService.trackLength
        if (!len || len <= 0 || !isFinite(len)) return 0.0
        return Math.min(1.0, Math.max(0.0, MediaService.currentPosition / len))
    }
    readonly property string formattedPosition: {
        // Prefer daemon state
        if (daemonPlayerState !== null) {
            return root._formatTime(daemonPlayerState.position_ms)
        }
        return MediaService.positionString
    }
    readonly property string formattedLength: {
        // Prefer daemon state
        if (daemonPlayerState !== null && daemonPlayerState.track !== null) {
            return root._formatTime(daemonPlayerState.track.duration_ms)
        }
        return MediaService.lengthString
    }

    // ── Playback state ─────────────────────────────────────────────────
    // Prefer daemon state when available, fall back to MPRIS
    readonly property bool isPlaying: {
        if (daemonPlayerState !== null) {
            return daemonPlayerState.is_playing
        }
        return hasPlayer && MediaService.isPlaying
    }
    readonly property bool canGoPrev: {
        if (daemonPlayerState !== null) {
            return daemonPlayerState.can_prev
        }
        return hasPlayer && MediaService.canGoPrevious
    }
    readonly property bool canGoNext: {
        if (daemonPlayerState !== null) {
            return daemonPlayerState.can_next
        }
        return hasPlayer && MediaService.canGoNext
    }
    readonly property bool canSeek: {
        if (daemonPlayerState !== null) {
            return daemonPlayerState.can_seek
        }
        return hasPlayer && MediaService.canSeek
    }

    // Playback control methods
    function playPause() {
        if (daemonAvailable) {
            if (root.isPlaying) {
                return root.ipcClient.pause()
            }
            if (root.daemonPlayerState !== null && root.daemonPlayerState.track !== null) {
                return root.ipcClient.playTrack(root.daemonPlayerState.track.uri)
            }
            return false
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
        if (daemonAvailable && root.daemonPlayerState !== null) {
            var duration = root.daemonPlayerState.duration_ms || (root.daemonPlayerState.track ? root.daemonPlayerState.track.duration_ms : 0)
            if (duration > 0) {
                return root.ipcClient.seek(Math.round(duration * fraction))
            }
            return false
        }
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
