#!/bin/bash

echo "🔧 Setting up Keycloak realm and client..."

# Wait for Keycloak to be ready
echo "Waiting for Keycloak to be ready..."
until curl -s http://localhost:8081/health/ready > /dev/null; do
    echo "Waiting for Keycloak..."
    sleep 2
done

echo "Keycloak is ready!"

# Get admin token
echo "Getting admin access token..."
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8081/realms/master/protocol/openid-connect/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "username=admin" \
  -d "password=admin" \
  -d "grant_type=password" \
  -d "client_id=admin-cli" | jq -r '.access_token')

if [ "$ADMIN_TOKEN" = "null" ] || [ -z "$ADMIN_TOKEN" ]; then
    echo "❌ Failed to get admin token"
    exit 1
fi

echo "✅ Got admin token"

# Create realm
echo "Creating realm 'myrealm'..."
curl -s -X POST http://localhost:8081/admin/realms \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "realm": "myrealm",
    "enabled": true,
    "displayName": "My Realm"
  }'

echo "✅ Realm created"

# Create client
echo "Creating client 'auth-gateway'..."
CLIENT_RESPONSE=$(curl -s -X POST http://localhost:8081/admin/realms/myrealm/clients \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "clientId": "auth-gateway",
    "enabled": true,
    "clientAuthenticatorType": "client-secret",
    "redirectUris": ["http://localhost:8080/callback"],
    "webOrigins": ["http://localhost:3000"],
    "standardFlowEnabled": true,
    "implicitFlowEnabled": false,
    "directAccessGrantsEnabled": false,
    "serviceAccountsEnabled": false,
    "publicClient": false,
    "protocol": "openid-connect"
  }')

echo "✅ Client created"

# Get client secret
echo "Getting client secret..."
CLIENT_ID=$(curl -s -X GET "http://localhost:8081/admin/realms/myrealm/clients?clientId=auth-gateway" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq -r '.[0].id')

CLIENT_SECRET=$(curl -s -X GET "http://localhost:8081/admin/realms/myrealm/clients/$CLIENT_ID/client-secret" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq -r '.value')

echo ""
echo "🎉 Keycloak setup complete!"
echo ""
echo "📋 Configuration Details:"
echo "   Realm: myrealm"
echo "   Client ID: auth-gateway"
echo "   Client Secret: $CLIENT_SECRET"
echo ""
echo "🔧 Next Steps:"
echo "   1. Update the client secret in auth-gateway/main.go:"
echo "      keycloakClientSecret = \"$CLIENT_SECRET\""
echo "   2. Start the auth gateway: cd auth-gateway && go run main.go"
echo "   3. Start the Next.js app: cd my-app && npm run dev"
echo ""