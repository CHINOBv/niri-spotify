// SearchView — overlay with search input and results list
import QtQuick
import QtQuick.Layouts
import QtQuick.Controls
import qs.Commons
import qs.Widgets

Item {
    id: root
    
    required property var viewModel
    required property var pluginApi
    
    // Visual properties
    readonly property int overlayWidth: 400
    readonly property int overlayHeight: 600
    readonly property int searchBarHeight: 56
    readonly property int resultItemHeight: 64
    
    width: overlayWidth
    height: overlayHeight
    
    // Background with slight blur effect
    Rectangle {
        anchors.fill: parent
        color: Qt.rgba(Color.mSurface.r, Color.mSurface.g, Color.mSurface.b, 0.95)
        border.color: Color.mSurfaceVariant
        border.width: 1
        radius: Style.radiusM
        
        // Semi-transparent overlay for blur simulation
        Rectangle {
            anchors.fill: parent
            color: Qt.rgba(0, 0, 0, 0.1)
        }
    }
    
    // Main layout
    ColumnLayout {
        anchors.fill: parent
        anchors.margins: Style.marginM
        spacing: Style.marginS
        
        // Search bar
        RowLayout {
            Layout.fillWidth: true
            Layout.preferredHeight: searchBarHeight
            spacing: Style.marginS
            
            NIconButton {
                icon: "arrow_back"
                Layout.alignment: Qt.AlignVCenter
                onClicked: root.visible = false
            }
            
            TextField {
                id: searchField
                Layout.fillWidth: true
                Layout.alignment: Qt.AlignVCenter
                placeholderText: "Search Spotify..."
                font.pixelSize: Style.fontSizeM
                color: Color.mOnSurface
                
                background: Rectangle {
                    color: Color.mSurfaceVariant
                    radius: Style.radiusS
                    opacity: 0.5
                    border.width: 1
                    border.color: Color.mSurfaceVariant
                }
                
                onTextChanged: viewModel.setQuery(text)
                
                focus: true
                
                Keys.onReturnPressed: {
                    // Keep focus on return
                    searchField.focus = true
                }
            }
            
            NIconButton {
                icon: viewModel.isSearching ? "hourglass_empty" : "search"
                enabled: !viewModel.isSearching
                Layout.alignment: Qt.AlignVCenter
                onClicked: searchField.focus = true
            }
        }
        
        // Error message
        NText {
            Layout.fillWidth: true
            text: viewModel.errorMessage
            color: Color.mError
            font.pixelSize: Style.fontSizeS
            visible: viewModel.hasError
            wrapMode: Text.WordWrap
        }
        
        // Results header
        RowLayout {
            Layout.fillWidth: true
            visible: viewModel.hasResults && !viewModel.isSearching
            
            NText {
                text: "Tracks (" + viewModel.searchResults.tracks.length + ")"
                font.pixelSize: Style.fontSizeM
                font.weight: Font.Bold
                color: Color.mPrimary
            }
            
            Item { Layout.fillWidth: true }
            
            NText {
                text: "Albums (" + viewModel.searchResults.albums.length + ")"
                font.pixelSize: Style.fontSizeM
                font.weight: Font.Bold
                color: Color.mSecondary
                opacity: 0.7
            }
            
            NText {
                text: "Artists (" + viewModel.searchResults.artists.length + ")"
                font.pixelSize: Style.fontSizeM
                font.weight: Font.Bold
                color: Color.mSecondary
                opacity: 0.7
            }
        }
        
        // Results list
        ListView {
            id: resultsList
            Layout.fillWidth: true
            Layout.fillHeight: true
            model: viewModel.searchResults.tracks
            delegate: Item {
                width: parent.width
                height: resultItemHeight
                
                RowLayout {
                    anchors.fill: parent
                    spacing: Style.marginS
                    
                    // Album art placeholder
                    Rectangle {
                        Layout.preferredWidth: 48
                        Layout.preferredHeight: 48
                        color: Color.mSurfaceVariant
                        radius: Style.radiusS
                        
                        Image {
                            anchors.fill: parent
                            anchors.margins: 4
                            source: modelData.album && modelData.album.art_url ? modelData.album.art_url : ""
                            fillMode: Image.PreserveAspectFit
                            asynchronous: true
                        }
                    }
                    
                    // Track info
                    ColumnLayout {
                        Layout.fillWidth: true
                        Layout.alignment: Qt.AlignVCenter
                        spacing: 2
                        
                        NText {
                            text: modelData.title || "Unknown Track"
                            font.pixelSize: Style.fontSizeM
                            font.weight: Font.Medium
                            color: Color.mOnSurface
                            elide: Text.ElideRight
                        }
                        
                        NText {
                            text: ((modelData.artists && modelData.artists.length > 0 && modelData.artists[0].name) ? modelData.artists[0].name : "") + " • " + ((modelData.album && modelData.album.title) ? modelData.album.title : "")
                            font.pixelSize: Style.fontSizeS
                            color: Color.mOnSurfaceVariant
                            elide: Text.ElideRight
                            opacity: 0.8
                        }
                        
                        NText {
                            text: modelData.durationMs ? root._formatDuration(modelData.durationMs) : ""
                            font.pixelSize: Style.fontSizeXS
                            color: Color.mOnSurfaceVariant
                            opacity: 0.6
                        }
                    }
                    
                    // Play button
                    NIconButton {
                        icon: "play_arrow"
                        Layout.alignment: Qt.AlignVCenter
                        colorBg: Color.mPrimary
                        onClicked: {
                            viewModel.playTrack(modelData.uri)
                            root.visible = false // Close search after playing
                        }
                    }
                }
                
                MouseArea {
                    anchors.fill: parent
                    hoverEnabled: true
                    onClicked: viewModel.playTrack(modelData.uri)
                    cursorShape: Qt.PointingHandCursor
                }
            }
            
            // Loading indicator
            footer: Item {
                width: parent.width
                height: viewModel.isSearching ? 48 : 0
                
                RowLayout {
                    anchors.centerIn: parent
                    spacing: Style.marginS
                    
                    Item {
                        width: 24
                        height: 24
                        
                        // Simple spinning indicator
                        Rectangle {
                            anchors.centerIn: parent
                            width: 24
                            height: 24
                            color: Color.mPrimary
                            radius: 12
                            
                            NumberAnimation on rotation {
                                from: 0
                                to: 360
                                duration: 1000
                                loops: Animation.Infinite
                                running: viewModel.isSearching
                            }
                        }
                    }
                    
                    NText {
                        text: "Searching..."
                        font.pixelSize: Style.fontSizeS
                        color: Color.mOnSurfaceVariant
                    }
                }
            }
        }
    }
    
    // Duration formatting helper
    function _formatDuration(ms) {
        if (!ms || ms <= 0) return ""
        
        var seconds = Math.floor(ms / 1000)
        var minutes = Math.floor(seconds / 60)
        seconds = seconds % 60
        
        return minutes + ":" + (seconds < 10 ? "0" : "") + seconds
    }
    
    // Close when clicking outside
    MouseArea {
        anchors.fill: parent
        propagateComposedEvents: true
        onClicked: function(mouse) {
            if (!mouse.accepted) {
                root.visible = false
            }
        }
    }
}
