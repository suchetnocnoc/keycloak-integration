package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	KeycloakHost         string
	AuthGatewayURL       string
	KeycloakRealm        string
	KeycloakClientID     string
	KeycloakClientSecret string
	FrontendURL          string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  .env file not found, using system environment variables")
	}

	cfg := &Config{
		KeycloakHost:         os.Getenv("KEYCLOAK_HOST"),
		AuthGatewayURL:       os.Getenv("AUTH_GATEWAY_URL"),
		KeycloakRealm:        os.Getenv("KEYCLOAK_REALM"),
		KeycloakClientID:     os.Getenv("KEYCLOAK_CLIENT_ID"),
		KeycloakClientSecret: os.Getenv("KEYCLOAK_CLIENT_SECRET"),
		FrontendURL:          os.Getenv("FRONTEND_URL"),
	}

	// Basic validation
	required := map[string]string{
		"KEYCLOAK_HOST":          cfg.KeycloakHost,
		"AUTH_GATEWAY_URL":       cfg.AuthGatewayURL,
		"KEYCLOAK_REALM":         cfg.KeycloakRealm,
		"KEYCLOAK_CLIENT_ID":     cfg.KeycloakClientID,
		"KEYCLOAK_CLIENT_SECRET": cfg.KeycloakClientSecret,
	}
	for key, val := range required {
		if val == "" {
			log.Fatalf("Missing required env var: %s", key)
		}
	}

	return cfg
}
