package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

type Config struct {
	AppName      string
	AppPort      string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	SSOIssuer    string
	Scope        string
	CookieName   string
	SessionTTL   time.Duration
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func Load() (Config, error) {
	appName := getEnv("APP_NAME", "Notes")
	appPort := getEnv("APP_PORT", "9001")
	clientID := getEnv("APP_CLIENT_ID", "")
	clientSecret := getEnv("APP_CLIENT_SECRET", "")
	redirectURI := getEnv("APP_REDIRECT_URI", "http://localhost:9001/callback")
	ssoIssuer := strings.TrimSuffix(getEnv("APP_SSO_ISSUER", "http://localhost:8080"), "/")
	scope := getEnv("APP_SCOPE", "openid")
	cookieName := getEnv("APP_COOKIE_NAME", strings.ToLower(appName)+"_session")
	sessionTTL := getEnv("APP_SESSION_TTL", "8h")

	if clientID == "" || clientSecret == "" {
		return Config{}, errors.New("APP_CLIENT_ID and APP_CLIENT_SECRET are required")
	}
	// on localhost the browser shares cookies across ports, so the app must not reuse the SSO's cookie name
	if strings.EqualFold(cookieName, "SSO_session") {
		return Config{}, errors.New("APP_COOKIE_NAME must not be SSO_session")
	}
	ttl, err := time.ParseDuration(sessionTTL)
	if err != nil || ttl <= 0 {
		return Config{}, errors.New("invalid APP_SESSION_TTL")
	}

	return Config{
		AppName:      appName,
		AppPort:      appPort,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
		SSOIssuer:    ssoIssuer,
		Scope:        scope,
		CookieName:   cookieName,
		SessionTTL:   ttl,
	}, nil
}
