// IpcClient — QML adapter for daemon HTTP API over Unix socket
// Uses XMLHttpRequest to talk to the daemon at http://localhost:8080
import QtQuick

QtObject {
    id: root
    
    // Base URL for daemon API
    readonly property string baseUrl: "http://localhost:8080"
    
    // Timeout for requests in milliseconds
    readonly property int timeout: 5000
    
    // Error handling: returns null on error, logs to console
    function _handleError(xhr, operation) {
        console.error("IPC error for " + operation + ":", xhr.status, xhr.statusText, xhr.responseText)
        return null
    }
    
    // GET request helper
    function _get(endpoint) {
        var xhr = new XMLHttpRequest()
        xhr.timeout = root.timeout
        xhr.open("GET", root.baseUrl + endpoint, false) // synchronous for simplicity
        xhr.send()
        
        if (xhr.status === 200) {
            try {
                return JSON.parse(xhr.responseText)
            } catch (e) {
                return xhr.responseText
            }
        }
        return root._handleError(xhr, "GET " + endpoint)
    }
    
    // POST request helper
    function _post(endpoint, data) {
        var xhr = new XMLHttpRequest()
        xhr.timeout = root.timeout
        xhr.open("POST", root.baseUrl + endpoint, false)
        xhr.setRequestHeader("Content-Type", "application/json")
        xhr.send(JSON.stringify(data))
        
        if (xhr.status === 200) {
            try {
                return JSON.parse(xhr.responseText)
            } catch (e) {
                return xhr.responseText
            }
        }
        return root._handleError(xhr, "POST " + endpoint)
    }
    
    // Auth status check
    function getAuthStatus() {
        return root._get("/auth/status")
    }
    
    // User info
    function getUserInfo() {
        return root._get("/me")
    }
    
    // Login - opens browser for OAuth flow
    function login() {
        Qt.openUrlExternally(root.baseUrl + "/login")
        return true
    }
    
    // Logout
    function logout() {
        var result = root._get("/logout")
        return result !== null
    }
    
    // Search catalog
    function search(query) {
        if (!query || query.trim() === "") {
            return { tracks: [], albums: [], artists: [], totalCounts: {} }
        }
        return root._get("/search?q=" + encodeURIComponent(query.trim()))
    }
    
    // Playback commands
    function playTrack(uri) {
        if (!uri) return false
        var result = root._post("/player/play", { uri: uri })
        return result !== null
    }

    function resume() {
        var result = root._post("/player/play", {})
        return result !== null
    }
    
    function pause() {
        // Note: PUT /player/pause endpoint not yet implemented in daemon
        // For now, we'll use a simple POST to trigger pause
        var result = root._post("/player/pause", {})
        return result !== null
    }
    
    function next() {
        var result = root._post("/player/next", {})
        return result !== null
    }
    
    function previous() {
        var result = root._post("/player/previous", {})
        return result !== null
    }
    
    function seek(positionMs) {
        var result = root._post("/player/seek", { position_ms: positionMs })
        return result !== null
    }
    
    function setVolume(volume) {
        var result = root._post("/player/volume", { volume_percent: Math.round(volume * 100) })
        return result !== null
    }
    
    // Health check
    function checkHealth() {
        return root._get("/health")
    }

    // Get player state
    function getPlayerState() {
        return root._get("/player/state")
    }
}
