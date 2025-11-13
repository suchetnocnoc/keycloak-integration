# Complete Setup Guide

## Prerequisites
- Podman
- Go 1.24+ 
- Node.js 18+
- jq (for automated setup script)

## Quick Setup (Automated)

1. **Start Keycloak:**
   ```bash
   podman compose up -d keycloak
   ```

2. **Setup Keycloak (automated):**
   ```bash
   ./setup-keycloak.sh
   ```
   This will create the realm and client, and show you the client secret.

3. **Update the client secret in auth-gateway/main.go:**
   ```go
   keycloakClientSecret = "YOUR_CLIENT_SECRET_FROM_STEP_2"
   ```

4. **Start all services:**
   ```bash
   ./start-services.sh
   ```

## Manual Setup

### 1. Start Keycloak
```bash
podman compose up -d keycloak
```

### 2. Configure Keycloak Manually
1. Go to http://localhost:8081
2. Login with `admin/admin`
3. Create a new realm called `myrealm`
4. In the realm, create a new client:
   - Client ID: `auth-gateway`
   - Client authentication: `ON` (confidential client)
   - Valid redirect URIs: `http://localhost:8080/callback`
   - Web origins: `http://localhost:3000`
5. Go to the Credentials tab and copy the Client Secret
6. Update `keycloakClientSecret` in `auth-gateway/main.go`

### 3. Start Auth Gateway (BFF)
```bash
cd auth-gateway
go run main.go
```

### 4. Start Next.js App
```bash
cd my-app
npm install
npm run dev
```

## Testing the Application

1. Open http://localhost:3000
2. You should see the authentication status page
3. Click "Login (Redirect to Keycloak)"
4. You'll be redirected to Keycloak login page
5. Create a user account or login
6. After successful authentication, you'll be redirected back to the app
7. The app should now show "Authenticated" status and display protected data

## Architecture Explained

### Components
- **Keycloak (Port 8081)**: Identity Provider (IdP)
- **Auth Gateway (Port 8080)**: Backend for Frontend (BFF) - OAuth2 client
- **Next.js App (Port 3000)**: Frontend application

### Authentication Flow
1. User clicks login → Frontend redirects to BFF `/login`
2. BFF redirects to Keycloak authorization endpoint
3. User authenticates with Keycloak
4. Keycloak redirects to BFF `/callback` with authorization code
5. BFF exchanges code for access/refresh tokens
6. BFF creates server-side session and sets secure cookie
7. BFF redirects user back to frontend
8. Frontend can now access protected BFF endpoints using session cookie

### Security Features
- **BFF Pattern**: Tokens stored server-side, only session cookie on client
- **Secure Cookies**: HttpOnly, SameSite protection
- **CORS Protection**: Configured for cross-origin requests
- **Token Revocation**: Proper logout with token revocation
- **CSRF Protection**: State parameter in OAuth flow

## Troubleshooting

### Common Issues

1. **CORS Errors**
   - Ensure Next.js runs on port 3000
   - Check CORS middleware in auth-gateway
   - Verify Web Origins in Keycloak client config

2. **Keycloak Connection Failed**
   - Check if Keycloak is running: `podman ps`
   - Verify port 8081 is accessible
   - Check Podman logs: `podman compose logs keycloak`

3. **Invalid Client Credentials**
   - Verify client secret in auth-gateway/main.go
   - Check client configuration in Keycloak
   - Ensure client authentication is enabled

4. **Redirect URI Mismatch**
   - Verify redirect URI in Keycloak: `http://localhost:8080/callback`
   - Check auth-gateway configuration

5. **Session Issues**
   - Clear browser cookies
   - Check browser network tab for cookie transmission
   - Verify session storage in BFF logs

### Debug Mode
Enable debug logging in auth-gateway by adding:
```go
gin.SetMode(gin.DebugMode)
```

### Logs to Check
- Auth Gateway: Console output
- Keycloak: `podman compose logs keycloak`
- Next.js: Browser console and network tab

## Production Considerations

For production deployment, consider:
- Use Redis/database for session storage instead of in-memory
- Implement proper session expiration and cleanup
- Use HTTPS for all communications
- Implement proper error handling and logging
- Use environment variables for configuration
- Implement rate limiting and security headers
- Use proper session ID generation (UUID/ULID)
- Implement token refresh logic