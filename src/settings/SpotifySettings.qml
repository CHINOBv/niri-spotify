import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import qs.Commons
import qs.Widgets

// SpotifySettings — settings page: position, size preset, opacity, visualizer toggle (spec C1–C4)
// Persisted by PluginAPI.settings — no custom save logic (spec C5)

Item {
  id: root
  required property var pluginApi

  readonly property var _settings: pluginApi && pluginApi.pluginSettings ? pluginApi.pluginSettings : {}
  readonly property var _defaults: pluginApi && pluginApi.manifest && pluginApi.manifest.metadata && pluginApi.manifest.metadata.defaultSettings ? pluginApi.manifest.metadata.defaultSettings : {}

  // ── Read setting with default fallback ────────────────────────────────
  function _get(key, defaultValue) {
    return _settings[key] !== undefined ? _settings[key] : (_defaults[key] !== undefined ? _defaults[key] : defaultValue)
  }
  function _set(key, value) {
    if (pluginApi && pluginApi.pluginSettings) {
      pluginApi.pluginSettings[key] = value
    }
  }

  implicitWidth: 360
  implicitHeight: childrenRect.height + Style.marginM

  ColumnLayout {
    anchors.fill: parent
    anchors.margins: Style.marginM
    spacing: Style.marginM

    // ── SECTION: Screen Position (spec C1) ──────────────────────────────
    NText {
      Layout.fillWidth: true
      text: "Screen Position"
      font.pixelSize: Style.fontSizeM
      font.weight: Font.Bold
      color: Color.mOnSurface
    }

    RowLayout {
      spacing: Style.marginS

      NText {
        text: "Vertical:"
        font.pixelSize: Style.fontSizeS
        color: Color.mSecondary
      }
      ComboBox {
        Layout.fillWidth: true
        textRole: "label"
        model: [{ label: "Top", value: "top" }, { label: "Bottom", value: "bottom" }]
        currentIndex: _get("position", "bottom-right").startsWith("top") ? 0 : 1
        onActivated: {
          var h = _get("position", "bottom-right").split("-")[1] || "right"
          _set("position", model[currentIndex].value + "-" + h)
        }
      }
      NText {
        text: "Horizontal:"
        font.pixelSize: Style.fontSizeS
        color: Color.mSecondary
      }
      ComboBox {
        Layout.fillWidth: true
        textRole: "label"
        model: [{ label: "Left", value: "left" }, { label: "Right", value: "right" }]
        currentIndex: _get("position", "bottom-right").indexOf("right") >= 0 ? 1 : 0
        onActivated: {
          var v = _get("position", "bottom-right").split("-")[0] || "bottom"
          _set("position", v + "-" + model[currentIndex].value)
        }
      }
    }

    // ── Separator ────────────────────────────────────────────────────────
    Item {
      Layout.fillWidth: true
      implicitHeight: 1
      Rectangle {
        anchors.fill: parent
        color: Color.mSurfaceVariant
        opacity: 0.3
      }
    }

    // ── SECTION: Size Preset (spec C2) ───────────────────────────────────
    NText {
      Layout.fillWidth: true
      text: "Size Preset"
      font.pixelSize: Style.fontSizeM
      font.weight: Font.Bold
      color: Color.mOnSurface
    }

    ComboBox {
      id: sizeCombo
      Layout.fillWidth: true
      textRole: "label"
      model: [{ label: "Full — album art + metadata + controls", value: "full" },
              { label: "Compact — album art + play/pause only", value: "compact" }]
      currentIndex: _get("sizePreset", "full") === "compact" ? 1 : 0
      onActivated: _set("sizePreset", model[currentIndex].value)
    }

    // ── Separator ────────────────────────────────────────────────────────
    Item {
      Layout.fillWidth: true
      implicitHeight: 1
      Rectangle {
        anchors.fill: parent
        color: Color.mSurfaceVariant
        opacity: 0.3
      }
    }

    // ── SECTION: Opacity (spec C3) ───────────────────────────────────────
    NText {
      id: opacityLabel
      Layout.fillWidth: true
      font.pixelSize: Style.fontSizeM
      font.weight: Font.Bold
      color: Color.mOnSurface
      // Label reacts to slider value (live:false means only updates on release)
      text: "Opacity: " + Math.round(opacitySlider.value * 100) + "%"
    }

    Slider {
      id: opacitySlider
      Layout.fillWidth: true
      from: 0.3; to: 1.0; stepSize: 0.05
      value: _get("opacity", 1.0)
      live: false
      handle: Item {}
      onMoved: _set("opacity", opacitySlider.value)
      background: Item {
        implicitHeight: 6
        Rectangle {
          anchors.fill: parent
          radius: 3
          color: Color.mSurfaceVariant
        }
        Rectangle {
          width: opacitySlider.visualPosition * parent.width
          height: parent.height
          radius: 3
          color: Color.mPrimary
        }
      }
    }

    // ── Separator ────────────────────────────────────────────────────────
    Item {
      Layout.fillWidth: true
      implicitHeight: 1
      Rectangle {
        anchors.fill: parent
        color: Color.mSurfaceVariant
        opacity: 0.3
      }
    }

    // ── SECTION: Visualizer (spec C4) ─────────────────────────────────────
    NText {
        Layout.fillWidth: true
        text: "Visualizer"
        font.pixelSize: Style.fontSizeM
        font.weight: Font.Bold
        color: Color.mOnSurface
    }

    RowLayout {
        spacing: Style.marginS

        NText {
            text: _get("showVisualizer", true) ? "Shows spectrum bars beneath album art" : "Disabled"
            font.pixelSize: Style.fontSizeS
            color: Color.mSecondary
            Layout.fillWidth: true
            elide: Text.ElideRight
        }
        CheckBox {
            id: visualizerCheck
            checked: _get("showVisualizer", true)
            onToggled: _set("showVisualizer", visualizerCheck.checked)
        }
    }
    
    // ── Separator ────────────────────────────────────────────────────────
    Item {
        Layout.fillWidth: true
        implicitHeight: 1
        Rectangle {
            anchors.fill: parent
            color: Color.mSurfaceVariant
            opacity: 0.3
        }
    }
    
    // ── SECTION: Spotify Account ────────────────────────────────────────
    NText {
        Layout.fillWidth: true
        text: "Spotify Account"
        font.pixelSize: Style.fontSizeM
        font.weight: Font.Bold
        color: Color.mOnSurface
    }
    
    // Add IPC client for auth status
    IpcClient {
        id: ipcClient
    }
    
    // Auth status and controls
    ColumnLayout {
        Layout.fillWidth: true
        spacing: Style.marginS
        
        // Auth status
        RowLayout {
            spacing: Style.marginS
            Layout.fillWidth: true
            
            NText {
                id: authStatusText
                text: "Checking auth status..."
                font.pixelSize: Style.fontSizeS
                color: Color.mOnSurfaceVariant
                Layout.fillWidth: true
            }
            
            Button {
                id: authActionButton
                text: "Login"
                enabled: false
                Layout.alignment: Qt.AlignRight
                
                onClicked: {
                    if (authStatusText.text.includes("authenticated")) {
                        // Logout
                        ipcClient.logout()
                        authStatusText.text = "Logged out"
                        authActionButton.text = "Login"
                    } else {
                        // Login
                        ipcClient.login()
                        // Status will update on next check
                        authStatusText.text = "Logging in..."
                    }
                }
            }
        }
        
        // Daemon health status
        RowLayout {
            spacing: Style.marginS
            Layout.fillWidth: true
            
            NText {
                id: daemonStatusText
                text: "Checking daemon..."
                font.pixelSize: Style.fontSizeXS
                color: Color.mOnSurfaceVariant
                opacity: 0.8
                Layout.fillWidth: true
            }
        }
    }
    
    // Check auth status on load
    Component.onCompleted: {
        var health = ipcClient.checkHealth()
        if (health !== null && health.daemon === "ok") {
            daemonStatusText.text = "Daemon running"
            daemonStatusText.color = Color.mPrimary
            
            var authStatus = ipcClient.getAuthStatus()
            if (authStatus !== null) {
                if (authStatus.status === "authenticated") {
                    authStatusText.text = "Connected to Spotify"
                    authStatusText.color = Color.mPrimary
                    authActionButton.text = "Logout"
                    authActionButton.enabled = true
                } else {
                    authStatusText.text = "Not connected - login required"
                    authStatusText.color = Color.mError
                    authActionButton.text = "Login"
                    authActionButton.enabled = true
                }
            } else {
                authStatusText.text = "Failed to check auth status"
                authStatusText.color = Color.mError
            }
        } else {
            daemonStatusText.text = "Daemon not running - fallback to MPRIS"
            daemonStatusText.color = Color.mError
            authStatusText.text = "Daemon required for full functionality"
            authStatusText.color = Color.mError
        }
    }
}
