// SearchViewModel — reactive search state for SearchView
// Handles debouncing, IPC calls, and result management
import QtQuick

Item {
    id: root
    
    // Dependencies
    required property var ipcClient
    
    // Search state
    property string query: ""
    property bool isSearching: false
    property bool hasResults: false
    property bool hasError: false
    property string errorMessage: ""
    
    // Search results
    property var searchResults: ({
        tracks: [],
        albums: [],
        artists: [],
        totalCounts: {}
    })
    
    // Debounce timer for search
    property int debounceInterval: 300 // ms
    property bool debouncePending: false
    
    Timer {
        id: debounceTimer
        interval: root.debounceInterval
        running: root.debouncePending
        repeat: false
        onTriggered: root._executeSearch()
    }
    
    // Set query with debounced search
    function setQuery(newQuery) {
        if (newQuery === root.query) {
            return
        }
        root.query = newQuery
        
        if (newQuery.trim() === "") {
            // Clear results immediately for empty query
            root.searchResults = { tracks: [], albums: [], artists: [], totalCounts: {} }
            root.hasResults = false
            root.hasError = false
            root.errorMessage = ""
            return
        }
        
        // Start debounce
        root.isSearching = true
        root.debouncePending = true
        debounceTimer.restart()
    }
    
    // Execute the actual search
    function _executeSearch() {
        root.debouncePending = false
        
        if (root.query.trim() === "") {
            root.isSearching = false
            return
        }
        
        try {
            var results = root.ipcClient.search(root.query)
            
            if (results === null) {
                root.hasError = true
                root.errorMessage = "Failed to connect to daemon"
                root.hasResults = false
            } else {
                root.searchResults = results
                root.hasResults = results.tracks.length > 0 || results.albums.length > 0 || results.artists.length > 0
                root.hasError = false
                root.errorMessage = ""
            }
        } catch (e) {
            root.hasError = true
            root.errorMessage = "Search failed: " + e.message
            root.hasResults = false
        }
        
        root.isSearching = false
    }
    
    // Play a track
    function playTrack(uri) {
        if (!uri) return false
        return root.ipcClient.playTrack(uri)
    }
    
    // Reset search state
    function reset() {
        root.query = ""
        root.searchResults = { tracks: [], albums: [], artists: [], totalCounts: {} }
        root.isSearching = false
        root.hasResults = false
        root.hasError = false
        root.errorMessage = ""
    }
}
