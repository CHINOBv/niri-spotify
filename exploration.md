# Exploration: Full Spotify Player Implementation

## Current State

The existing `niri-spotify-widget` is a Noctalia QML desktop widget that:
- Displays now-playing metadata via MPRIS (ncspot as backend)
- Shows album art, track info, progress bar, and basic controls
- Uses placeholder animations for visualizer
- Relies on `MediaService` singleton for MPRIS integration
- Has compact/full size modes and hide-on-idle behavior

**Key Limitation**: Currently only works as a "now-playing" display, not a full player. Cannot search/browse catalog or initiate playback.

## Affected Areas

- `src/qml/WidgetViewModel.qml` — needs search, catalog browsing, playback initiation
- `src/qml/PlaybackControls.qml` — needs expanded controls (volume, shuffle, repeat)
- `src/qml/SpectrumBars.qml` — needs real audio spectrum data
- `src/qml/SpotifyWidget.qml` — needs search UI, results display, queue management
- New files needed: search components, OAuth flow, backend service integration

## Approaches

### 1. **Web Playback SDK + Web API**
- **Description**: Browser-based Spotify player using official JavaScript SDK + REST API
- **Pros**: 
  - Official Spotify support
  - Full catalog access via Web API
  - Web Playback SDK handles audio streaming
  - Can implement Spotify Connect device
- **Cons**:
  - **Legal**: Cannot use in commercial projects without Spotify approval
  - Requires browser environment (Electron or web view)
  - Complex OAuth flow with PKCE
  - Premium account required
  - Rate limits apply
- **Effort**: High (OAuth, browser integration, legal compliance)

### 2. **librespot Daemon + Web API**
- **Description**: Rust-based librespot as background service + Web API for catalog
- **Pros**:
  - Open source, MIT licensed
  - Supports Spotify Connect (can act as receiver)
  - Multiple audio backends (ALSA, PulseAudio, etc.)
  - Can cache credentials and audio
  - Full playback control
- **Cons**:
  - Requires Rust compilation or package installation
  - Daemon process management needed
  - Still needs Web API for search/catalog
  - Spotify may block (against ToS but widely used)
  - Premium required
- **Effort**: Medium-High (daemon integration, IPC, OAuth)

### 3. **Hybrid: librespot + MPRIS Fallback**
- **Description**: Use librespot when available, fall back to MPRIS (ncspot/Spotify desktop)
- **Pros**:
  - Best compatibility
  - Works with existing MPRIS infrastructure
  - Progressive enhancement approach
  - Can leverage existing widget code
- **Cons**:
  - Complex conditional logic
  - Two different playback backends to maintain
  - Inconsistent feature availability
- **Effort**: High (dual backend management)

### 4. **Spotify Desktop + Web API**
- **Description**: Control official Spotify desktop app via DBus/MPRIS + Web API for catalog
- **Pros**:
  - Uses official Spotify client
  - No legal concerns
  - Full feature support
  - No daemon management
- **Cons**:
  - Requires Spotify desktop installed
  - Limited to desktop environment
  - Still needs Web API OAuth for search
  - MPRIS has limited metadata
- **Effort**: Medium (OAuth + MPRIS integration)

## Recommendation

**Approach #2: librespot Daemon + Web API** with Hexagonal Architecture

**Why**:
- ✅ Open source, no legal restrictions (MIT licensed)
- ✅ Full Spotify Connect support (can be discovery device)
- ✅ Background audio playback capability
- ✅ Can implement proper audio visualization
- ✅ Aligns with user's request for Hexagonal Architecture
- ✅ Future-proof: can switch backends without UI changes

**Architecture**:
```
┌─────────────────────────────────────────────────────┐
│                 Noctalia QML UI                      │
│  (SpotifyWidget, SearchView, PlaybackControls, etc.) │
└─────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────┐
│              Application Layer (QML/JS)             │
│  - Use cases: Search, PlayTrack, GetRecommendations  │
│  - ViewModels with reactive properties               │
└─────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────┐
│              Domain Layer (Pure QML/JS)             │
│  - Entities: Track, Album, Artist, Playlist          │
│  - Interfaces: SpotifyService, AudioService          │
│  - Business logic independent of backends            │
└─────────────────────────────────────────────────────┘
                            │
                   ┌─────────┴─────────┐
                   │                   │
                   ▼                   ▼
┌───────────────────────┐   ┌───────────────────────┐
│   librespot Adapter   │   │   Web API Adapter    │
│  - Rust daemon IPC    │   │  - OAuth token mgmt  │
│  - Playback control    │   │  - Catalog search    │
│  - Audio spectrum     │   │  - User library      │
└───────────────────────┘   └───────────────────────┘
                   │                   │
                   ▼                   ▼
┌─────────────────────────────────────────────────────┐
│              Infrastructure Layer                    │
│  - librespot daemon (system service)                 │
│  - Spotify Web API (HTTPS)                          │
│  - Noctalia SpectrumService (if available)            │
│  - Local cache (SQLite for metadata)                 │
└─────────────────────────────────────────────────────┐
```

## Implementation Plan

### Phase 1: Architecture Foundation
- Create domain interfaces (`SpotifyService`, `AudioService`)
- Implement ViewModels with dependency injection
- Set up OAuth flow for Web API
- Add basic search UI components

### Phase 2: librespot Integration
- Package/compile librespot for CachyOS
- Create systemd service for background daemon
- Implement IPC adapter (JSON over stdio or HTTP API)
- Add playback control and spectrum data extraction

### Phase 3: Web API Catalog
- Implement search endpoints (tracks, albums, artists)
- Add browsing (featured playlists, new releases)
- Implement user library access
- Add queue management

### Phase 4: Visualizer
- Audio spectrum analysis from librespot audio tap
- Fallback to animated placeholder
- Integration with widget UI

## Risks

- **Legal**: librespot may violate Spotify ToS (widely used but not officially supported)
- **Technical**: Audio spectrum extraction complexity
- **OAuth**: Token management and refresh flow
- **Performance**: QML/JS may struggle with large catalog results
- **Compatibility**: Different Linux audio backends

## Ready for Proposal

**Yes** — This exploration provides clear technical direction. Recommend proposing:
1. Hexagonal Architecture with domain/application/infrastructure layers
2. librespot + Web API as primary backend
3. Progressive implementation starting with search and playback
4. OAuth flow design and token storage strategy
5. Visualizer as stretch goal with fallback

**Next Steps**:
- Create technical design document
- Break down into implementation tasks
- Address OAuth security considerations
- Research librespot audio tap for visualizer