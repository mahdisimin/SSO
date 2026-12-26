package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	IssuerAddress string
	IssuerPort    string
	KeyPath       string
	TestUsername  string
	TestPassword  string
	TestUserID    string
	SessionTTL    time.Duration
	CookieSecure  bool
	SessionStore  string
	RedisHost     string
	InstanceID    string
	LbPort        string
	LbBackends    string

	ClientNoteId          string
	ClientNoteName        string
	ClientNoteSecret      string
	ClientNoteRedirectUri []string

	ClientCalendarId          string
	ClientCalendarName        string
	ClientCalendarSecret      string
	ClientCalendarRedirectUri []string

	CodeTTL        time.Duration
	AccessTokenTTL time.Duration
	IdTokenTTL     time.Duration
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Load() (Config, error) {

	SSO_ISSUER := getEnv("SSO_ISSUER", "http://localhost:8080")
	SSO_PORT := getEnv("SSO_PORT", "8080")
	SSO_KEY_PATH := getEnv("SSO_KEY_PATH", "./secrets/signing.pem")
	SSO_SEED_USERNAME := getEnv("SSO_SEED_USERNAME", "")
	SSO_SEED_PASSWORD := getEnv("SSO_SEED_PASSWORD", "")
	SSO_SESSION_TTL := getEnv("SSO_SESSION_TTL", "8h")
	SSO_COOKIE_SECURE := getEnv("SSO_COOKIE_SECURE", "false")
	SSO_ISSUER = strings.TrimSuffix(SSO_ISSUER, "/")
	SSO_SESSION_STORE := getEnv("SSO_SESSION_STORE", "memory")
	SSO_REDIS_ADDR := getEnv("SSO_REDIS_ADDR", "localhost:6379")
	SSO_SEED_USERID := getEnv("SSO_SEED_USERID", "")
	SSO_INSTANCE_ID := getEnv("SSO_INSTANCE_ID", "sso")
	SSO_LB_PORT := getEnv("SSO_LB_PORT", "8080")
	SSO_LB_BACKENDS := getEnv("SSO_LB_BACKENDS", "http://localhost:8081,http://localhost:8082")

	SSO_CLIENT_NOTE_ID := getEnv("SSO_CLIENT_NOTES_ID", "")
	SSO_CLIENT_NOTE_NAME := getEnv("SSO_CLIENT_NOTES_NAME", "")
	SSO_CLIENT_NOTE_SECRET := getEnv("SSO_CLIENT_NOTES_SECRET", "")
	SSO_CLIENT_NOTE_REDIRECT_URI := getEnv("SSO_CLIENT_NOTES_REDIRECT_URI", "")

	SSO_CLIENT_CALENDAR_ID := getEnv("SSO_CLIENT_CALENDAR_ID", "")
	SSO_CLIENT_CALENDAR_NAME := getEnv("SSO_CLIENT_CALENDAR_NAME", "")
	SSO_CLIENT_CALENDAR_SECRET := getEnv("SSO_CLIENT_CALENDAR_SECRET", "")
	SSO_CLIENT_CALENDAR_REDIRECT_URI := getEnv("SSO_CLIENT_CALENDAR_REDIRECT_URI", "")

	SSO_CODE_TTL := getEnv("SSO_CODE_TTL", "60s")
	SSO_ACCESS_TOKEN_TTL := getEnv("SSO_ACCESS_TOKEN_TTL", "15m")

	SessionTTL, err := time.ParseDuration(SSO_SESSION_TTL)
	if err != nil {
		return Config{}, errors.New("invalid SSO_SESSION_TTL")

	}

	CodeTTL, errCodeTTL := time.ParseDuration(SSO_CODE_TTL)
	if errCodeTTL != nil {
		return Config{}, errors.New("invalid SSO_CODE_TTL")

	}

	accessTokenTTL, errAccessTokenTTL := time.ParseDuration(SSO_ACCESS_TOKEN_TTL)
	if errAccessTokenTTL != nil {
		return Config{}, errors.New("invalid SSO_ACCESS_TOKEN_TTL")
	}
	idTokenTTL, errIdTokenTTL := time.ParseDuration(SSO_ACCESS_TOKEN_TTL)
	if errIdTokenTTL != nil {
		return Config{}, errors.New("invalid SSO_ACCESS_TOKEN_TTL")
	}

	ssoSecureBool, errorConv := strconv.ParseBool(SSO_COOKIE_SECURE)
	if errorConv != nil {
		return Config{}, errors.New("invalid SSO_COOKIE_SECURE")
	}

	var SsoClientNoteRedirectUriList []string
	var SsoClientCalendarRedirectUriList []string

	if SSO_CLIENT_NOTE_REDIRECT_URI != "" {
		SsoClientNoteRedirectUriList = strings.Split(SSO_CLIENT_NOTE_REDIRECT_URI, ",")
	}

	if SSO_CLIENT_CALENDAR_REDIRECT_URI != "" {
		SsoClientCalendarRedirectUriList = strings.Split(SSO_CLIENT_CALENDAR_REDIRECT_URI, ",")
	}

	config := Config{
		IssuerAddress:             SSO_ISSUER,
		IssuerPort:                SSO_PORT,
		KeyPath:                   SSO_KEY_PATH,
		TestUsername:              SSO_SEED_USERNAME,
		TestPassword:              SSO_SEED_PASSWORD,
		TestUserID:                SSO_SEED_USERID,
		SessionTTL:                SessionTTL,
		CookieSecure:              ssoSecureBool,
		SessionStore:              SSO_SESSION_STORE,
		RedisHost:                 SSO_REDIS_ADDR,
		InstanceID:                SSO_INSTANCE_ID,
		LbPort:                    SSO_LB_PORT,
		LbBackends:                SSO_LB_BACKENDS,
		ClientNoteId:              SSO_CLIENT_NOTE_ID,
		ClientNoteName:            SSO_CLIENT_NOTE_NAME,
		ClientNoteSecret:          SSO_CLIENT_NOTE_SECRET,
		ClientNoteRedirectUri:     SsoClientNoteRedirectUriList,
		ClientCalendarId:          SSO_CLIENT_CALENDAR_ID,
		ClientCalendarName:        SSO_CLIENT_CALENDAR_NAME,
		ClientCalendarSecret:      SSO_CLIENT_CALENDAR_SECRET,
		ClientCalendarRedirectUri: SsoClientCalendarRedirectUriList,
		CodeTTL:                   CodeTTL,
		AccessTokenTTL:            accessTokenTTL,
		IdTokenTTL:                idTokenTTL,
	}
	return config, nil
}
