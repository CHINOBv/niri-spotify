# Niri Spotify Widget - Full Player Implementation

This directory contains the implementation of the full Spotify player feature for the Niri Spotify widget.

## Current Status (PR2 - Unit 2)

This is the second PR in a chained series implementing the full Spotify player. This PR includes:

- **OAuth PKCE flow**: Real Spotify authentication with PKCE
- **Spotify Web API adapter**: Real API calls for search and user info
- **Secret Service integration**: Secure token storage using libsecret
- **Token management**: Automatic refresh and expiration handling
- **Updated daemon**: Wired with real OAuth endpoints

## Architecture

The implementation follows Clean/Hexagonal Architecture:

- **Domain layer**: Pure business logic, no external dependencies
- **Application layer**: Use cases that coordinate domain operations
- **Infrastructure layer**: Adapters that implement ports for external systems

## Running the Daemon (Development)

```bash
# Set your Spotify client ID (required for OAuth)
export SPOTIFY_CLIENT_ID="your-client-id"

# Build and run the daemon
go run src/daemon/main.go

# Test endpoints
curl http://localhost:8080/health
curl http://localhost:8080/auth/status

# Start OAuth flow
# Open this URL in browser: http://localhost:8080/login
```

## Setup Instructions

### 1. Spotify Developer Account

1. Go to [Spotify Developer Dashboard](https://developer.spotify.com/dashboard/)
2. Create a new application
3. Add `http://localhost:8080/callback` as a redirect URI
4. Note your Client ID (set as `SPOTIFY_CLIENT_ID` environment variable)

### 2. Dependencies

```bash
# Install Go 1.21+
# Install libsecret for token storage (Linux)
sudo apt-get install libsecret-1-dev

# Install Go dependencies
go mod download
```

## OAuth Flow

1. Widget calls `/login` endpoint
2. Daemon generates PKCE code verifier and challenge
3. Browser opens Spotify auth page
4. User logs in and authorizes
5. Spotify redirects to `/callback` with auth code
6. Daemon exchanges code for tokens
7. Tokens stored securely in Secret Service
8. Browser window closes automatically

## Token Management

- Access tokens automatically refresh when expired
- Tokens stored securely using libsecret (GNOME Keyring/KWallet compatible)
- No tokens ever stored in plain text or logs

## Next Steps

- PR3: Librespot + MPRIS adapters  
- PR4: QML UI surfaces + IPC wiring

## Development Notes

- Real Spotify API calls are now implemented
- OAuth PKCE flow is fully functional
- Token storage is secure using system keyring
- The daemon still uses HTTP on localhost (Unix socket planned for production)

## Testing

The implementation includes integration tests for OAuth flow:

```bash
# Run tests
go test ./adapters/...
```

## Security Notes

- Never commit your Spotify Client ID or Client Secret
- Tokens are stored securely in the system keyring
- No sensitive data is logged or exposed to the widget