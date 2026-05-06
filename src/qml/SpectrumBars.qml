import QtQuick
import QtQuick.Layouts
import qs.Commons

// SpectrumBars — vanilla QtQuick visualizer (no NSpectrum dependency)
// Renders a row of bars behind album art when active.
// Binds to SpectrumService data if available; falls back to idle pulse otherwise.
// Design R8 / S6 visualizer background layer.

Item {
  id: root

  // Whether the visualizer should render at all (gated by isPlaying + full mode + toggle)
  property bool active: false

  // Array of 16 bar values (0.0–1.0). Bind to SpectrumService when available.
  property var barValues: {
    var arr = []
    for (var i = 0; i < 16; i++) arr.push(0.0)
    return arr
  }

  implicitWidth: 120
  implicitHeight: 120
  visible: active

  // Idle pulse animation — keeps visualizer alive even without data source
  property real _pulse: 0.0
  NumberAnimation on _pulse {
    loops: Animation.Infinite
    from: 0.0; to: 1.0
    duration: 1200
    easing.type: Easing.InOutSine
  }

  function _barHeight(idx) {
    // When SpectrumService provides real data, barValues[idx] drives height.
    // Fallback: sine-based idle pattern.
    var v = (barValues && barValues[idx] && barValues[idx] > 0.01)
        ? barValues[idx]
        : 0.05 + 0.12 * Math.sin(_pulse * Math.PI * 2 + idx * 0.6)
    return Math.max(0.03, Math.min(1.0, v))
  }

  RowLayout {
    anchors.centerIn: parent
    spacing: 2
    width: Math.min(parent.width * 0.85, 120)
    height: parent.height * 0.7

    Repeater {
      model: 16
      delegate: Rectangle {
        Layout.alignment: Qt.AlignBottom
        Layout.fillHeight: false
        Layout.preferredWidth: Math.max(2, parent.width / 16 - 2)
        height: _barHeight(index) * parent.height
        radius: 1
        color: Color.mPrimary
        opacity: 0.35 + _barHeight(index) * 0.45

        Behavior on height {
          SmoothedAnimation { velocity: 120 }
        }
      }
    }
  }
}
