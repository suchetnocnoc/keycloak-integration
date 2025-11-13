# Keycloak Authentication Demo

This project demonstrates how to integrate Keycloak with a Next.js frontend using a Go BFF (Backend for Frontend) pattern.

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Next.js App   │    │  Auth Gateway   │    │    Keycloak     │
│   (Frontend)    │◄──►│     (BFF)       │◄──►│ (Identity Provider)
│   Port: 3000    │    │   Port: 8080    │    │   Port: 8081    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## How It Works

1. **Authentication Flow:**
   - User clicks login in Next.js app
   - App redirects to BFF `/login` endpoint
   - BFF redirects to Keycloak for authentication
   - User authenticates with Keycloak
   - Keycloak redirects back to BFF with authorization code
   - BFF exchanges code for tokens and creates session
   - BFF sets secure session cookie and redirects back to app

2. **Session Management:**
   - BFF stores tokens server-side (in memory for demo)
   - Client only receives secure session cookie
   - All API calls include session cookie for authentication

## Quick Start

### Option 1: Use the Setup Script
```bash
./start-services.sh
```

### Option 2: Manual Setup

1. **Start Keycloak:**
   ```bash
   podman compose up -d keycloak
   ```

2. **Configure Keycloak:**
   - Go to http://localhost:8081
   - Login with `admin/admin`
   - Create realm: `myrealm`
   - Create client: `auth-gateway`
     - Client authentication: ON
     - Valid redirect URIs: `http://localhost:8080/callback`
     - Web origins: `http://localhost:3000`
   - Copy client secret and update `keycloakClientSecret` in `auth-gateway/main.go`

3. **Start Auth Gateway:**
   ```bash
   cd auth-gateway
   go run main.go
   ```

4. **Start Next.js App:**
   ```bash
   cd my-app
   npm install
   npm run dev
   ```

## Testing the Flow

1. Open http://localhost:3000
2. Click "Login (Redirect to Keycloak)"
3. You'll be redirected to Keycloak login
4. After authentication, you'll be redirected back to the app
5. The app will show your authenticated status and protected data

## Key Files

- `auth-gateway/main.go` - Go BFF with OAuth2 flow
- `my-app/app/page.tsx` - Next.js frontend with auth UI
- `compose.yml` - Keycloak container setup

## Security Features

- ✅ PKCE (Proof Key for Code Exchange) ready
- ✅ Secure session cookies (HttpOnly)
- ✅ CORS protection
- ✅ Token revocation on logout
- ✅ Server-side token storage (BFF pattern)

## Troubleshooting

### CORS Issues
- Ensure Next.js runs on port 3000
- Check CORS middleware in auth-gateway

### Keycloak Connection Issues
- Verify Keycloak is running on port 8081
- Check client configuration matches the code
- Ensure redirect URIs are correct

### Session Issues
- Clear browser cookies
- Check network tab for cookie transmission
- Verify session storage in BFF logs