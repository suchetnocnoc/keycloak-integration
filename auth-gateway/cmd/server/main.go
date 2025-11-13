// package main

// import (
// 	"context"
// 	"crypto/rand"
// 	"encoding/base64"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net/http"
// 	"net/url"
// 	"os"
// 	"strings"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"github.com/joho/godotenv"
// 	"golang.org/x/oauth2"
// )

// var (
// 	keycloakHost         string
// 	authGatewayURL       string
// 	keycloakRealm        string
// 	keycloakClientID     string
// 	keycloakClientSecret string
// 	frontendURL          string
// 	keycloakScopes       = []string{"openid", "profile", "email", "offline_access"}
// 	tokenStore           = make(map[string]*oauth2.Token)
// )

// // Load configuration from .env file
// func loadEnv() {
// 	if err := godotenv.Load(); err != nil {
// 		log.Println("Warning: .env file not found, using system environment variables.")
// 	}

// 	keycloakHost = os.Getenv("KEYCLOAK_HOST")
// 	authGatewayURL = os.Getenv("AUTH_GATEWAY_URL")
// 	keycloakRealm = os.Getenv("KEYCLOAK_REALM")
// 	keycloakClientID = os.Getenv("KEYCLOAK_CLIENT_ID")
// 	keycloakClientSecret = os.Getenv("KEYCLOAK_CLIENT_SECRET")
// 	frontendURL = os.Getenv("FRONTEND_URL")

// 	// Basic validation
// 	required := map[string]string{
// 		"KEYCLOAK_HOST":          keycloakHost,
// 		"AUTH_GATEWAY_URL":       authGatewayURL,
// 		"KEYCLOAK_REALM":         keycloakRealm,
// 		"KEYCLOAK_CLIENT_ID":     keycloakClientID,
// 		"KEYCLOAK_CLIENT_SECRET": keycloakClientSecret,
// 	}

// 	for key, val := range required {
// 		if val == "" {
// 			log.Fatalf("Missing required environment variable: %s", key)
// 		}
// 	}
// }

// func initOAuth2Config() *oauth2.Config {
// 	authURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/auth", keycloakHost, keycloakRealm)
// 	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", keycloakHost, keycloakRealm)

// 	return &oauth2.Config{
// 		ClientID:     keycloakClientID,
// 		ClientSecret: keycloakClientSecret,
// 		RedirectURL:  fmt.Sprintf("%s/callback", authGatewayURL),
// 		Scopes:       keycloakScopes,
// 		Endpoint: oauth2.Endpoint{
// 			AuthURL:  authURL,
// 			TokenURL: tokenURL,
// 		},
// 	}
// }

// func authRequired() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		cookie, err := c.Cookie("auth_session")
// 		if err != nil || cookie == "" {
// 			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "details": "Session cookie is missing."})
// 			c.Abort()
// 			return
// 		}

// 		if _, exists := tokenStore[cookie]; !exists {
// 			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "details": "Invalid or expired session ID in token store."})
// 			c.Abort()
// 			return
// 		}

// 		c.Set("sessionID", cookie)
// 		c.Next()
// 	}
// }

// func loginHandler(c *gin.Context) {
// 	oauth2Conf := initOAuth2Config()
// 	state := generateState()
// 	authURL := oauth2Conf.AuthCodeURL(state)
// 	c.Redirect(http.StatusFound, authURL)
// }

// func generateState() string {
// 	b := make([]byte, 16)
// 	if _, err := rand.Read(b); err != nil {
// 		log.Fatal(err)
// 	}
// 	return base64.URLEncoding.EncodeToString(b)
// }

// func callbackHandler(c *gin.Context) {
// 	oauth2Conf := initOAuth2Config()

// 	code := c.Query("code")
// 	if code == "" {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Authorization code missing."})
// 		return
// 	}

// 	token, err := oauth2Conf.Exchange(context.Background(), code)
// 	if err != nil {
// 		log.Printf("Token exchange failed: %v", err)
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange authorization code for tokens."})
// 		return
// 	}

// 	sessionID := generateSessionID()
// 	tokenStore[sessionID] = token

// 	c.SetCookie("auth_session", sessionID, int(token.Expiry.Sub(time.Now()).Seconds()), "/", "", false, true)
// 	log.Printf("User successfully logged in. Session ID: %s", sessionID)
// 	c.Redirect(http.StatusFound, frontendURL)
// }

// func logoutHandler(c *gin.Context) {
// 	sessionID, err := c.Cookie("auth_session")
// 	if err != nil || sessionID == "" {
// 		c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully (or session was already terminated)."})
// 		return
// 	}

// 	c.SetCookie("auth_session", "", -1, "/", "", false, true)

// 	if token, exists := tokenStore[sessionID]; exists && token.RefreshToken != "" {
// 		revokeURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/revoke", keycloakHost, keycloakRealm)

// 		form := url.Values{}
// 		form.Add("token", token.RefreshToken)
// 		form.Add("token_type_hint", "refresh_token")

// 		req, err := http.NewRequest("POST", revokeURL, strings.NewReader(form.Encode()))
// 		if err == nil {
// 			req.SetBasicAuth(keycloakClientID, keycloakClientSecret)
// 			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

// 			client := &http.Client{Timeout: 5 * time.Second}
// 			resp, err := client.Do(req)

// 			if err != nil {
// 				log.Printf("Warning: Failed to contact Keycloak for token revocation: %v", err)
// 			} else if resp.StatusCode != http.StatusOK {
// 				body, _ := io.ReadAll(resp.Body)
// 				log.Printf("Warning: Keycloak token revocation failed with status %d: %s", resp.StatusCode, string(body))
// 			} else {
// 				log.Printf("Successfully revoked refresh token for session: %s", sessionID)
// 			}
// 			if resp != nil {
// 				resp.Body.Close()
// 			}
// 		}

// 		delete(tokenStore, sessionID)
// 	}

// 	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully."})
// }

// func protectedDataHandler(c *gin.Context) {
// 	sessionID := c.MustGet("sessionID").(string)
// 	token := tokenStore[sessionID]

// 	c.JSON(http.StatusOK, gin.H{
// 		"message":          "Access granted to protected resource!",
// 		"user_id":          "user-from-token-123",
// 		"tokens_available": "Access, ID, Refresh",
// 		"data":             "Secured application data.",
// 		"token_expiry":     token.Expiry.Format(time.RFC3339),
// 		"session_id":       sessionID,
// 	})
// }

// func corsMiddleware() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		origin := c.Request.Header.Get("Origin")
// 		if origin == frontendURL {
// 			c.Header("Access-Control-Allow-Origin", origin)
// 		}
// 		c.Header("Access-Control-Allow-Credentials", "true")
// 		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
// 		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

// 		if c.Request.Method == "OPTIONS" {
// 			c.AbortWithStatus(204)
// 			return
// 		}

// 		c.Next()
// 	}
// }

// func generateSessionID() string {
// 	return fmt.Sprintf("sess-%d", time.Now().UnixNano())
// }

// func main() {
// 	loadEnv()

// 	router := gin.Default()
// 	router.SetTrustedProxies(nil)
// 	router.Use(corsMiddleware())

// 	router.GET("/", func(c *gin.Context) {
// 		c.JSON(http.StatusOK, gin.H{"message": "Welcome to Auth Gateway! POST to /login to start authentication. POST to /logout to end session."})
// 	})
// 	router.POST("/login", loginHandler)
// 	router.GET("/callback", callbackHandler)
// 	router.POST("/logout", logoutHandler)

// 	api := router.Group("/api")
// 	api.Use(authRequired())
// 	{
// 		api.GET("/data", protectedDataHandler)
// 	}

// 	log.Println("Starting Auth Gateway on :8080")
// 	if err := router.Run(":8080"); err != nil {
// 		log.Fatal(err)
// 	}
// }

package main

import (
	"log"

	"auth-gateway/internal/auth"
	"auth-gateway/internal/config"
	"auth-gateway/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	router := gin.Default()
	router.SetTrustedProxies(nil)

	// Apply CORS middleware globally
	router.Use(auth.CORSMiddleware(cfg.FrontendURL))

	routes.RegisterRoutes(router, cfg)

	log.Println("🚀 Starting Auth Gateway on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
