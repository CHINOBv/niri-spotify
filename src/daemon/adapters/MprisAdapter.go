package adapters

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"niri-spotify-daemon/domain"
	"niri-spotify-daemon/ports"

	"github.com/godbus/dbus"
	"github.com/godbus/dbus/introspect"
)

const mprisIntrospection = `
<node>
  <interface name="org.mpris.MediaPlayer2">
    <method name="Raise"/>
    <method name="Quit"/>
    <property name="CanQuit" type="b" access="read"/>
    <property name="CanRaise" type="b" access="read"/>
    <property name="HasTrackList" type="b" access="read"/>
    <property name="Identity" type="s" access="read"/>
    <property name="SupportedUriSchemes" type="as" access="read"/>
    <property name="SupportedMimeTypes" type="as" access="read"/>
  </interface>
  <interface name="org.mpris.MediaPlayer2.Player">
    <method name="Next"/>
    <method name="Previous"/>
    <method name="Pause"/>
    <method name="PlayPause"/>
    <method name="Stop"/>
    <method name="Play"/>
    <method name="Seek"><arg direction="in" name="Offset" type="x"/></method>
    <method name="SetPosition"><arg direction="in" name="TrackId" type="o"/><arg direction="in" name="Position" type="x"/></method>
    <method name="OpenUri"><arg direction="in" name="Uri" type="s"/></method>
    <signal name="Seeked"><arg name="Position" type="x"/></signal>
    <property name="PlaybackStatus" type="s" access="read"/>
    <property name="Metadata" type="a{sv}" access="read"/>
    <property name="Position" type="x" access="read"/>
    <property name="CanGoNext" type="b" access="read"/>
    <property name="CanGoPrevious" type="b" access="read"/>
    <property name="CanPlay" type="b" access="read"/>
    <property name="CanPause" type="b" access="read"/>
    <property name="CanSeek" type="b" access="read"/>
    <property name="CanControl" type="b" access="read"/>
    <property name="Volume" type="d" access="readwrite"/>
  </interface>
  <interface name="org.freedesktop.DBus.Properties">
    <method name="Get"><arg direction="in" name="interface_name" type="s"/><arg direction="in" name="property_name" type="s"/><arg direction="out" name="value" type="v"/></method>
    <method name="GetAll"><arg direction="in" name="interface_name" type="s"/><arg direction="out" name="properties" type="a{sv}"/></method>
    <method name="Set"><arg direction="in" name="interface_name" type="s"/><arg direction="in" name="property_name" type="s"/><arg direction="in" name="value" type="v"/></method>
    <signal name="PropertiesChanged"><arg name="interface_name" type="s"/><arg name="changed_properties" type="a{sv}"/><arg name="invalidated_properties" type="as"/></signal>
  </interface>` + introspect.IntrospectDataString + `
</node>`

// MprisAdapter implements MPRIS Media Player 2 interface over DBus
type MprisAdapter struct {
	conn                  *dbus.Conn
	serviceName           string
	objectPath            dbus.ObjectPath
	playerStatePort       ports.PlayerStatePort
	spotifyStateAdapter   *SpotifyPlayerStateAdapter
	playbackPort          ports.PlaybackPort
	state                 *domain.PlayerState
	stateMutex            sync.RWMutex
	propertyChangedSignal *dbus.Signal
	ctx                   context.Context
	cancel                context.CancelFunc
	unsubscribeState      func()
	pollInterval          time.Duration
	pollTimer             *time.Timer
	pollMutex             sync.Mutex
}

// NewMprisAdapter creates a new MPRIS adapter
func NewMprisAdapter(playerStatePort ports.PlayerStatePort, playbackPort ports.PlaybackPort) *MprisAdapter {
	spotifyStateAdapter, _ := playerStatePort.(*SpotifyPlayerStateAdapter)
	return &MprisAdapter{
		serviceName:         "org.mpris.MediaPlayer2.niri_spotify",
		objectPath:          dbus.ObjectPath("/org/mpris/MediaPlayer2"),
		playerStatePort:     playerStatePort,
		spotifyStateAdapter: spotifyStateAdapter,
		playbackPort:        playbackPort,
		pollInterval:        5 * time.Second,
	}
}

// Start exports the MPRIS interface on DBus and starts polling
func (m *MprisAdapter) Start() error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return fmt.Errorf("failed to connect to session bus: %w", err)
	}
	m.conn = conn

	// Request the service name
	reply, err := conn.RequestName(m.serviceName, dbus.NameFlagDoNotQueue)
	if err != nil {
		return fmt.Errorf("failed to request service name: %w", err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		return fmt.Errorf("service name already taken: %d", reply)
	}

	// Export the MPRIS object
	conn.Export(m, m.objectPath, "org.mpris.MediaPlayer2")
	conn.Export(m, m.objectPath, "org.mpris.MediaPlayer2.Player")

	// Export properties
	conn.Export(m, m.objectPath, "org.freedesktop.DBus.Properties")
	conn.Export(introspect.Introspectable(mprisIntrospection), m.objectPath, "org.freedesktop.DBus.Introspectable")

	// Create context for cleanup
	m.ctx, m.cancel = context.WithCancel(context.Background())
	m.unsubscribeState = m.playerStatePort.Subscribe(func(state *domain.PlayerState) {
		m.setState(state)
	})

	// Start initial state polling
	m.startPolling()

	log.Printf("MPRIS service exported as %s on %s", m.serviceName, m.objectPath)
	return nil
}

// Close cleans up the MPRIS interface.
func (m *MprisAdapter) Close() error {
	if m.cancel != nil {
		m.cancel()
	}
	if m.unsubscribeState != nil {
		m.unsubscribeState()
	}
	if m.pollTimer != nil {
		m.pollTimer.Stop()
	}
	if m.conn != nil {
		m.conn.Close()
	}
	return nil
}

// startPolling starts the state polling timer
func (m *MprisAdapter) startPolling() {
	m.pollMutex.Lock()
	defer m.pollMutex.Unlock()

	if m.pollTimer != nil {
		m.pollTimer.Stop()
	}

	// Update state immediately
	m.updateState()

	// Start polling timer
	m.pollTimer = time.AfterFunc(m.pollInterval, func() {
		select {
		case <-m.ctx.Done():
			return
		default:
			m.updateState()
			m.startPolling() // Restart timer
		}
	})
}

// updateState fetches current player state and updates internal cache
func (m *MprisAdapter) updateState() {
	state, err := m.playerStatePort.CurrentState()
	if err != nil {
		log.Printf("Failed to get player state: %v", err)
		return
	}
	m.setState(state)
}

func (m *MprisAdapter) setState(state *domain.PlayerState) {
	changed := false
	m.stateMutex.Lock()
	if m.state == nil || !m.statesEqual(m.state, state) {
		m.state = state
		changed = true
	}
	m.stateMutex.Unlock()

	// Emit after releasing the write lock. emitPropertiesChanged reads state.
	if changed {
		m.emitPropertiesChanged()
	}
}

// statesEqual compares two player states for equality
func (m *MprisAdapter) statesEqual(a, b *domain.PlayerState) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	return a.IsPlaying == b.IsPlaying &&
		a.PositionMs == b.PositionMs &&
		a.Volume == b.Volume &&
		(a.Track == nil && b.Track == nil ||
			(a.Track != nil && b.Track != nil &&
				a.Track.ID == b.Track.ID &&
				a.Track.Title == b.Track.Title))
}

// emitPropertiesChanged emits the PropertiesChanged signal
func (m *MprisAdapter) emitPropertiesChanged() {
	if m.conn == nil {
		return
	}

	interfaceName := "org.mpris.MediaPlayer2.Player"
	changedProps := make(map[string]dbus.Variant)
	invalidatedProps := []string{}

	m.stateMutex.RLock()
	defer m.stateMutex.RUnlock()

	if m.state != nil {
		changedProps["PlaybackStatus"] = dbus.MakeVariant(m.getPlaybackStatus())
		changedProps["Metadata"] = dbus.MakeVariant(m.getMetadata())
		changedProps["Position"] = dbus.MakeVariant(int64(m.state.PositionMs * 1000)) // microseconds
		changedProps["Volume"] = dbus.MakeVariant(m.state.Volume)
		log.Printf("MPRIS PropertiesChanged: status=%s track=%s positionMs=%d", m.getPlaybackStatus(), m.trackIDForLog(m.state), m.state.PositionMs)
	}

	m.conn.Emit(m.objectPath, "org.freedesktop.DBus.Properties.PropertiesChanged", interfaceName, changedProps, invalidatedProps)
}

// Get implements org.freedesktop.DBus.Properties.Get
func (m *MprisAdapter) Get(interfaceName, propertyName string) (dbus.Variant, *dbus.Error) {
	switch interfaceName {
	case "org.mpris.MediaPlayer2":
		return m.getRootProperty(propertyName)
	case "org.mpris.MediaPlayer2.Player":
		return m.getPlayerProperty(propertyName)
	}
	return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.InvalidArgs", []interface{}{fmt.Sprintf("Unknown interface or property: %s.%s", interfaceName, propertyName)})
}

// GetAll implements org.freedesktop.DBus.Properties.GetAll
func (m *MprisAdapter) GetAll(interfaceName string) (map[string]dbus.Variant, *dbus.Error) {
	switch interfaceName {
	case "org.mpris.MediaPlayer2":
		return m.getRootProperties(), nil
	case "org.mpris.MediaPlayer2.Player":
		return m.getPlayerProperties(), nil
	}
	return nil, dbus.NewError("org.freedesktop.DBus.Error.InvalidArgs", []interface{}{fmt.Sprintf("Unknown interface: %s", interfaceName)})
}

// getRootProperty gets a property from org.mpris.MediaPlayer2
func (m *MprisAdapter) getRootProperty(name string) (dbus.Variant, *dbus.Error) {
	switch name {
	case "CanQuit":
		return dbus.MakeVariant(true), nil
	case "CanRaise":
		return dbus.MakeVariant(false), nil
	case "HasTrackList":
		return dbus.MakeVariant(false), nil
	case "Identity":
		return dbus.MakeVariant("Niri Spotify Widget"), nil
	case "SupportedUriSchemes":
		return dbus.MakeVariant([]string{"spotify"}), nil
	case "SupportedMimeTypes":
		return dbus.MakeVariant([]string{}), nil
	}
	return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.InvalidArgs", []interface{}{fmt.Sprintf("Unknown property: %s", name)})
}

// getRootProperties gets all properties from org.mpris.MediaPlayer2
func (m *MprisAdapter) getRootProperties() map[string]dbus.Variant {
	props := make(map[string]dbus.Variant)
	props["CanQuit"] = dbus.MakeVariant(true)
	props["CanRaise"] = dbus.MakeVariant(false)
	props["HasTrackList"] = dbus.MakeVariant(false)
	props["Identity"] = dbus.MakeVariant("Niri Spotify Widget")
	props["SupportedUriSchemes"] = dbus.MakeVariant([]string{"spotify"})
	props["SupportedMimeTypes"] = dbus.MakeVariant([]string{})
	return props
}

// getPlayerProperty gets a property from org.mpris.MediaPlayer2.Player
func (m *MprisAdapter) getPlayerProperty(name string) (dbus.Variant, *dbus.Error) {
	m.stateMutex.RLock()
	defer m.stateMutex.RUnlock()
	state := m.safeState()

	switch name {
	case "PlaybackStatus":
		return dbus.MakeVariant(m.getPlaybackStatus()), nil
	case "Metadata":
		return dbus.MakeVariant(m.getMetadata()), nil
	case "Position":
		return dbus.MakeVariant(int64(state.PositionMs * 1000)), nil // microseconds
	case "CanGoNext":
		return dbus.MakeVariant(state.CanNext), nil
	case "CanGoPrevious":
		return dbus.MakeVariant(state.CanPrev), nil
	case "CanPlay":
		return dbus.MakeVariant(true), nil
	case "CanPause":
		return dbus.MakeVariant(true), nil
	case "CanSeek":
		return dbus.MakeVariant(state.CanSeek), nil
	case "CanControl":
		return dbus.MakeVariant(true), nil
	case "Volume":
		return dbus.MakeVariant(state.Volume), nil
	}
	return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.InvalidArgs", []interface{}{fmt.Sprintf("Unknown property: %s", name)})
}

// getPlayerProperties gets all properties from org.mpris.MediaPlayer2.Player
func (m *MprisAdapter) getPlayerProperties() map[string]dbus.Variant {
	m.stateMutex.RLock()
	defer m.stateMutex.RUnlock()
	state := m.safeState()

	props := make(map[string]dbus.Variant)
	props["PlaybackStatus"] = dbus.MakeVariant(m.getPlaybackStatus())
	props["Metadata"] = dbus.MakeVariant(m.getMetadata())
	props["Position"] = dbus.MakeVariant(int64(state.PositionMs * 1000)) // microseconds
	props["CanGoNext"] = dbus.MakeVariant(state.CanNext)
	props["CanGoPrevious"] = dbus.MakeVariant(state.CanPrev)
	props["CanPlay"] = dbus.MakeVariant(true)
	props["CanPause"] = dbus.MakeVariant(true)
	props["CanSeek"] = dbus.MakeVariant(state.CanSeek)
	props["CanControl"] = dbus.MakeVariant(true)
	props["Volume"] = dbus.MakeVariant(state.Volume)
	return props
}

func (m *MprisAdapter) safeState() *domain.PlayerState {
	if m.state != nil {
		return m.state
	}
	return &domain.PlayerState{}
}

// getPlaybackStatus returns the MPRIS playback status
func (m *MprisAdapter) getPlaybackStatus() string {
	if m.state == nil {
		return "Stopped"
	}
	if m.state.IsPlaying {
		return "Playing"
	}
	return "Paused"
}

// getMetadata returns the MPRIS metadata map
func (m *MprisAdapter) getMetadata() map[string]dbus.Variant {
	if m.state == nil || m.state.Track == nil {
		return make(map[string]dbus.Variant)
	}

	metadata := make(map[string]dbus.Variant)
	metadata["mpris:trackid"] = dbus.MakeVariant(dbus.ObjectPath(string(m.objectPath) + "/track/" + m.state.Track.ID))
	metadata["mpris:length"] = dbus.MakeVariant(int64(m.state.Track.DurationMs * 1000)) // microseconds
	metadata["xesam:title"] = dbus.MakeVariant(m.state.Track.Title)
	metadata["xesam:album"] = dbus.MakeVariant(m.state.Track.Album.Title)

	// Artists
	if len(m.state.Track.Artists) > 0 {
		artists := make([]string, len(m.state.Track.Artists))
		for i, artist := range m.state.Track.Artists {
			artists[i] = artist.Name
		}
		metadata["xesam:artist"] = dbus.MakeVariant(artists)
	}

	// Album art URL
	if m.state.Track.Album.ArtURL != "" {
		metadata["mpris:artUrl"] = dbus.MakeVariant(m.state.Track.Album.ArtURL)
	}

	return metadata
}

// PlayPause implements org.mpris.MediaPlayer2.Player.PlayPause
func (m *MprisAdapter) PlayPause() *dbus.Error {
	m.stateMutex.RLock()
	currentState := m.state
	log.Printf("MPRIS PlayPause received: status=%s track=%s positionMs=%d", m.playbackStatusForState(currentState), m.trackIDForLog(currentState), m.positionForLog(currentState))
	m.stateMutex.RUnlock()
	log.Printf("MPRIS PlayPause ignored: controls are handled by daemon HTTP endpoints to avoid Noctalia feedback loop")
	return nil
}

// Play implements org.mpris.MediaPlayer2.Player.Play
func (m *MprisAdapter) Play() *dbus.Error {
	m.stateMutex.RLock()
	log.Printf("MPRIS Play received: status=%s track=%s positionMs=%d", m.playbackStatusForState(m.state), m.trackIDForLog(m.state), m.positionForLog(m.state))
	m.stateMutex.RUnlock()
	log.Printf("MPRIS Play ignored: controls are handled by daemon HTTP endpoints to avoid Noctalia feedback loop")
	return nil
}

// Pause implements org.mpris.MediaPlayer2.Player.Pause
func (m *MprisAdapter) Pause() *dbus.Error {
	m.stateMutex.RLock()
	log.Printf("MPRIS Pause received: status=%s track=%s positionMs=%d", m.playbackStatusForState(m.state), m.trackIDForLog(m.state), m.positionForLog(m.state))
	m.stateMutex.RUnlock()
	log.Printf("MPRIS Pause ignored: controls are handled by daemon HTTP endpoints to avoid Noctalia feedback loop")
	return nil
}

// Next implements org.mpris.MediaPlayer2.Player.Next
func (m *MprisAdapter) Next() *dbus.Error {
	err := m.playbackPort.Next()
	if err != nil {
		return dbus.NewError("org.mpris.MediaPlayer2.Player.Failed", []interface{}{fmt.Sprintf("Failed to go to next track: %v", err)})
	}

	m.updateState()
	return nil
}

// Previous implements org.mpris.MediaPlayer2.Player.Previous
func (m *MprisAdapter) Previous() *dbus.Error {
	err := m.playbackPort.Prev()
	if err != nil {
		return dbus.NewError("org.mpris.MediaPlayer2.Player.Failed", []interface{}{fmt.Sprintf("Failed to go to previous track: %v", err)})
	}

	m.updateState()
	return nil
}

// Seek implements org.mpris.MediaPlayer2.Player.Seek
func (m *MprisAdapter) Seek(offset int64) *dbus.Error {
	m.stateMutex.RLock()
	state := m.safeState()
	log.Printf("MPRIS Seek received: offsetUs=%d status=%s track=%s positionMs=%d", offset, m.playbackStatusForState(state), m.trackIDForLog(state), state.PositionMs)
	m.stateMutex.RUnlock()

	if state.Track == nil {
		return dbus.NewError("org.mpris.MediaPlayer2.Player.Failed", []interface{}{"No track to seek"})
	}

	// MPRIS Seek is relative. Convert microseconds to milliseconds and clamp.
	positionMs := state.PositionMs + int(offset/1000)
	if positionMs < 0 {
		positionMs = 0
	}
	if state.DurationMs > 0 && positionMs > state.DurationMs {
		positionMs = state.DurationMs
	}

	err := m.playbackPort.Seek(positionMs)
	if err != nil {
		return dbus.NewError("org.mpris.MediaPlayer2.Player.Failed", []interface{}{fmt.Sprintf("Failed to seek: %v", err)})
	}

	m.updateState()
	return nil
}

// SetPosition implements org.mpris.MediaPlayer2.Player.SetPosition
func (m *MprisAdapter) SetPosition(trackID dbus.ObjectPath, position int64) *dbus.Error {
	m.stateMutex.RLock()
	state := m.safeState()
	log.Printf("MPRIS SetPosition received: trackID=%s positionUs=%d status=%s currentTrack=%s currentPositionMs=%d", trackID, position, m.playbackStatusForState(state), m.trackIDForLog(state), state.PositionMs)
	m.stateMutex.RUnlock()

	if state.Track == nil {
		return dbus.NewError("org.mpris.MediaPlayer2.Player.Failed", []interface{}{"No track to seek"})
	}

	positionMs := int(position / 1000)
	if positionMs < 0 {
		positionMs = 0
	}
	if state.DurationMs > 0 && positionMs > state.DurationMs {
		positionMs = state.DurationMs
	}

	if err := m.playbackPort.Seek(positionMs); err != nil {
		return dbus.NewError("org.mpris.MediaPlayer2.Player.Failed", []interface{}{fmt.Sprintf("Failed to seek: %v", err)})
	}
	state.PositionMs = positionMs
	m.setState(state)
	m.conn.Emit(m.objectPath, "org.mpris.MediaPlayer2.Player.Seeked", int64(positionMs*1000))
	return nil
}

// Stop implements org.mpris.MediaPlayer2.Player.Stop.
func (m *MprisAdapter) Stop() *dbus.Error {
	return m.Pause()
}

// OpenUri implements org.mpris.MediaPlayer2.Player.OpenUri.
func (m *MprisAdapter) OpenUri(uri string) *dbus.Error {
	log.Printf("MPRIS OpenUri received: uri=%s", uri)

	err := m.playbackPort.Play(uri, "")
	if err != nil {
		return dbus.NewError("org.mpris.MediaPlayer2.Player.Failed", []interface{}{fmt.Sprintf("Failed to open URI: %v", err)})
	}
	m.setPlayingOptimistic(true)
	m.updateState()
	return nil
}

func (m *MprisAdapter) playbackStatusForState(state *domain.PlayerState) string {
	if state == nil {
		return "Stopped"
	}
	if state.IsPlaying {
		return "Playing"
	}
	return "Paused"
}

func (m *MprisAdapter) trackIDForLog(state *domain.PlayerState) string {
	if state == nil || state.Track == nil {
		return ""
	}
	return state.Track.ID
}

func (m *MprisAdapter) positionForLog(state *domain.PlayerState) int {
	if state == nil {
		return 0
	}
	return state.PositionMs
}

func (m *MprisAdapter) setPlayingOptimistic(isPlaying bool) {
	if m.spotifyStateAdapter != nil {
		m.spotifyStateAdapter.SetPlayingOptimistic(isPlaying)
	}
}

// Quit implements org.mpris.MediaPlayer2.Quit
func (m *MprisAdapter) Quit() *dbus.Error {
	// We don't actually quit the daemon, just return success
	return nil
}

// Raise implements org.mpris.MediaPlayer2.Raise
func (m *MprisAdapter) Raise() *dbus.Error {
	// Not supported
	return dbus.NewError("org.mpris.MediaPlayer2.NotImplemented", []interface{}{"Raise not supported"})
}
