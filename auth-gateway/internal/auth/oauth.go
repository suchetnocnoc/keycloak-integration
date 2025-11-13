package auth

import (
	"fmt"

	"auth-gateway/internal/config"

	"golang.org/x/oauth2"
)

var keycloakScopes = []string{"openid", "profile", "email", "offline_access"}

func InitOAuth2Config(cfg *config.Config) *oauth2.Config {
	authURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/auth", cfg.KeycloakHost, cfg.KeycloakRealm)
	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", cfg.KeycloakHost, cfg.KeycloakRealm)

	return &oauth2.Config{
		ClientID:     cfg.KeycloakClientID,
		ClientSecret: cfg.KeycloakClientSecret,
		RedirectURL:  fmt.Sprintf("%s/callback", cfg.AuthGatewayURL),
		Scopes:       keycloakScopes,
		Endpoint: oauth2.Endpoint{
			AuthURL:  authURL,
			TokenURL: tokenURL,
		},
	}
}
