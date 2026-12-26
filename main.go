package main

import (
	"SSO/config"
	"SSO/delivery/router"
	"SSO/jwt"
	"SSO/keys"
	"SSO/logevent"
	"SSO/services"
	"SSO/services/auth"
	"SSO/services/client"
	"SSO/services/code"
	"SSO/services/token"
	"SSO/session"
	"SSO/user"
	"html/template"
	"log"
	"log/slog"
	"os"

	"github.com/redis/go-redis/v9"
)

func main() {
	err := config.LoadDotEnv(".env")
	if err != nil {
		log.Fatal("error on loading env variables : ", err)
	}
	cfg, confErr := config.Load()
	if confErr != nil {
		log.Fatal("error on loading config : ", confErr)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("instance", cfg.InstanceID)
	slog.SetDefault(logger)

	rsaKey, rsaLoadErr := keys.LoadOrGenerateKey(cfg.KeyPath)
	if rsaLoadErr != nil {
		log.Fatal("error on load / generate rsa key : ", rsaLoadErr)
	}
	Kid, errKeyID := keys.GenerateKID(&rsaKey.PublicKey)
	if errKeyID != nil {
		log.Fatal("error on generating kid : ", errKeyID)
	}
	issuer := services.NewIssuer(cfg.IssuerAddress)
	jwk := keys.NewJWK(rsaKey.PublicKey, Kid)
	jwks := keys.JWKs{Keys: []keys.JWK{*jwk}}

	UserDBStore := user.NewMemoryStore()
	ClientDBStore := client.NewMemoryStore()
	memoryStore := newMemorySessionStore(cfg)
	codeRedisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisHost,
		Password: "",
		DB:       0,
	},
	)
	codeStore := code.NewRedisStore(codeRedisClient)

	if cfg.TestUsername != "" && cfg.TestPassword != "" {
		NewUser := user.NewUser(cfg.TestUsername, "Test@gmail.com", cfg.TestPassword)
		if cfg.TestUserID != "" {
			NewUser.ID = cfg.TestUserID
		} else {
			logger.Warn("seed user id is empty",
				logevent.KeyEvent, logevent.SeedUserIDEmpty)
		}
		if err := UserDBStore.Create(NewUser); err != nil {
			log.Fatal("error on create user : ", err)
		}
	}
	if cfg.ClientNoteName == "" ||
		cfg.ClientNoteSecret == "" ||
		len(cfg.ClientNoteRedirectUri) == 0 ||
		cfg.ClientNoteId == "" ||
		cfg.ClientCalendarName == "" ||
		cfg.ClientCalendarSecret == "" ||
		len(cfg.ClientCalendarRedirectUri) == 0 ||
		cfg.ClientCalendarId == "" {
		logger.Warn("seed clients are empty",
			logevent.KeyEvent, logevent.SeedClientEmpty)
	} else {
		Notepad, errNotepad := client.NewClient(cfg.ClientNoteId, cfg.ClientNoteName, cfg.ClientNoteSecret, cfg.ClientNoteRedirectUri, client.TypeConfidential)
		if errNotepad != nil {
			log.Fatal("error on create client : ", errNotepad)
		}
		Calendar, errCalendar := client.NewClient(cfg.ClientCalendarId, cfg.ClientCalendarName, cfg.ClientCalendarSecret, cfg.ClientCalendarRedirectUri, client.TypeConfidential)
		if errCalendar != nil {
			log.Fatal("error on create client : ", errNotepad)
		}

		if err := ClientDBStore.Create(Notepad); err != nil {
			log.Fatal("error on create client : ", errNotepad)
		}
		if err := ClientDBStore.Create(Calendar); err != nil {
			log.Fatal("error on create client : ", errNotepad)
		}
	}
	tmpl, err := template.ParseGlob("web/template/*.html")
	if err != nil {
		log.Fatal("error on parsing templates : ", err)
	}
	authIns := auth.NewAuthService(UserDBStore, memoryStore, cfg.SessionTTL)
	clnIns := client.NewClnService(ClientDBStore)
	codeIns := code.NewCodeService(codeStore)
	signer := jwt.NewSigner(rsaKey, Kid)
	tokenIns := token.NewTokenSvc(signer, cfg.IssuerAddress, cfg.AccessTokenTTL)
	router.RouteResolver(cfg, issuer, jwks, tmpl, authIns, clnIns, codeIns, logger, tokenIns)

}

func newMemorySessionStore(cfg config.Config) session.Store {
	switch cfg.SessionStore {
	case "redis":
		{
			client := redis.NewClient(&redis.Options{
				Addr:     cfg.RedisHost,
				Password: "",
				DB:       0,
			},
			)
			rs := session.NewRedis(client)
			if err := rs.Client.Ping(rs.Ctx).Err(); err != nil {
				log.Fatal("error on connecting to redis : ", err)
			}
			return rs
		}
	case "memory":
		return session.NewMemoryStore()
	default:
		log.Fatal("invalid session store")
	}
	return nil
}
