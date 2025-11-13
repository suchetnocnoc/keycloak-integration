#!/bin/bash

echo "🚀 Starting Keycloak Authentication Demo"
echo "========================================"

# Check if Podman is running
if ! podman info > /dev/null 2>&1; then
    echo "❌ Podman is not running. Please start Podman first."
    exit 1
fi

echo "1️⃣ Starting Keycloak..."
podman compose up -d keycloak

echo "2️⃣ Waiting for Keycloak to be ready..."
sleep 10

echo "3️⃣ Starting Auth Gateway (BFF)..."
cd auth-gateway
go run main.go &
AUTH_GATEWAY_PID=$!
cd ..

echo "4️⃣ Starting Next.js App..."
cd my-app
npm run dev &
NEXTJS_PID=$!
cd ..

echo ""
echo "✅ All services started!"
echo ""
echo "📋 Service URLs:"
echo "   • Keycloak Admin: http://localhost:8081 (admin/admin)"
echo "   • Auth Gateway:   http://localhost:8080"
echo "   • Next.js App:    http://localhost:3000"
echo ""
echo "🔧 Setup Instructions:"
echo "   1. Go to Keycloak Admin Console: http://localhost:8081"
echo "   2. Login with admin/admin"
echo "   3. Create a realm called 'myrealm'"
echo "   4. Create a client called 'auth-gateway' with:"
echo "      - Client authentication: ON"
echo "      - Valid redirect URIs: http://localhost:8080/callback"
echo "      - Web origins: http://localhost:3000"
echo "   5. Copy the client secret and update it in auth-gateway/main.go"
echo ""
echo "Press Ctrl+C to stop all services"

# Wait for interrupt
trap 'echo "🛑 Stopping services..."; kill $AUTH_GATEWAY_PID $NEXTJS_PID 2>/dev/null; podman compose down; exit 0' INT
wait