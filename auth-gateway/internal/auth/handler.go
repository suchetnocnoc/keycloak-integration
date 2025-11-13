package auth

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"auth-gateway/internal/config"
	"auth-gateway/internal/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

var tokenStore = make(map[string]*oauth2.Token)

func LoginHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		oauth2Conf := InitOAuth2Config(cfg)
		state := utils.GenerateState()
		authURL := oauth2Conf.AuthCodeURL(state)
		c.Redirect(http.StatusFound, authURL)
	}
}

func CallbackHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		oauth2Conf := InitOAuth2Config(cfg)
		code := c.Query("code")
		if code == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Authorization code missing"})
			return
		}

		token, err := oauth2Conf.Exchange(context.Background(), code)
		if err != nil {
			log.Printf("Token exchange failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Token exchange failed"})
			return
		}

		sessionID := utils.GenerateSessionID()
		tokenStore[sessionID] = token

		c.SetCookie("auth_session", sessionID, int(token.Expiry.Sub(time.Now()).Seconds()), "/", "", false, true)
		c.Redirect(http.StatusFound, cfg.FrontendURL)
	}
}

func LogoutHandler(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, err := c.Cookie("auth_session")
		if err != nil || sessionID == "" {
			c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully (or session was already terminated)."})
			return
		}

		// Remove the cookie
		c.SetCookie("auth_session", "", -1, "/", "", false, true)

		if token, exists := tokenStore[sessionID]; exists && token.RefreshToken != "" {
			revokeURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/revoke", cfg.KeycloakHost, cfg.KeycloakRealm)

			form := url.Values{}
			form.Add("token", token.RefreshToken)
			form.Add("token_type_hint", "refresh_token")

			req, err := http.NewRequest("POST", revokeURL, strings.NewReader(form.Encode()))
			if err == nil {
				req.SetBasicAuth(cfg.KeycloakClientID, cfg.KeycloakClientSecret)
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

				client := &http.Client{Timeout: 5 * time.Second}
				resp, err := client.Do(req)

				if err != nil {
					log.Printf("⚠️  Failed to contact Keycloak for token revocation: %v", err)
				} else if resp.StatusCode != http.StatusOK {
					body, _ := io.ReadAll(resp.Body)
					log.Printf("⚠️  Keycloak token revocation failed (%d): %s", resp.StatusCode, string(body))
				} else {
					log.Printf("✅ Successfully revoked refresh token for session: %s", sessionID)
				}
				if resp != nil {
					resp.Body.Close()
				}
			}

			delete(tokenStore, sessionID)
		}

		c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully."})
	}
}

func ProtectedDataHandler(c *gin.Context) {
	sessionID := c.MustGet("sessionID").(string)
	token := tokenStore[sessionID]

	c.JSON(http.StatusOK, gin.H{
		"message":          "Access granted to protected resource!",
		"user_id":          "user-from-token-123",
		"tokens_available": "Access, ID, Refresh",
		"data":             "Secured application data.",
		"token_expiry":     token.Expiry.Format(time.RFC3339),
		"session_id":       sessionID,
	})
}
