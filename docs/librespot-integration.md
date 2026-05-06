# Librespot Integration

## Overview

The daemon starts `librespot` as a background Spotify Connect device.

Important: this adapter **does not** send playback commands to librespot over stdin. `librespot` is not a JSON command server. Playback commands will be issued through Spotify Web API/Connect against the device exposed by librespot.

## Configuration

Configured via environment variables:
- `LIBRESPOT_BINARY`: Path to librespot binary (default: `librespot`)
- `LIBRESPOT_NAME`: Device name (default: `niri-spotify`)
- `LIBRESPOT_DEVICE_TYPE`: Device type (default: `speaker`)
- `LIBRESPOT_CACHE_PATH`: Cache directory
- `LIBRESPOT_INITIAL_VOLUME`: Initial volume (0.0-1.0, default: 0.7)

## API

### Health Check
```
GET /health
```
Returns daemon and librespot status.

### Playback Control
```
POST /player/play
{"uri": "spotify:track:123"}
```

## Implementation Notes

- Librespot is started as a subprocess on daemon startup
- Basic process lifecycle and stderr logging
- Falls back to mock playback while Web API device control is not implemented
- Future slice: discover the librespot device and call Spotify Web API playback endpoints
