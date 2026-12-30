// Command sampleapp is a small OAuth 2.0 / OpenID Connect client app used to
// demo the SSO. One program, two apps: run it with the Notes env file or the
// Calendar env file. It does not import any SSO server package — a real
// client app knows the SSO only through HTTP and the public keys (JWKS).
//
//	go run ./apps/sampleapp apps/sampleapp/notes.local.env
//	go run ./apps/sampleapp apps/sampleapp/calendar.local.env
package main

import (
	"SSO/apps/sampleapp/config"
	"SSO/apps/sampleapp/delivery/router"
	"SSO/apps/sampleapp/logevent"
	"SSO/apps/sampleapp/services/login"
	"SSO/apps/sampleapp/session"
	"html/template"
	"log"
	"log/slog"
	"os"
)

func main() {
	if len(os.Args) > 1 {
		if err := config.LoadDotEnv(os.Args[1]); err != nil {
			log.Fatal("error on loading env file : ", err)
		}
	}
	cfg, confErr := config.Load()
	if confErr != nil {
		log.Fatal("error on loading config : ", confErr)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With(logevent.KeyApp, cfg.AppName)
	slog.SetDefault(logger)

	tmpl, errTmpl := template.ParseGlob("apps/sampleapp/web/template/*.html")
	if errTmpl != nil {
		log.Fatal("error on loading templates (run from the repo root) : ", errTmpl)
	}

	sessionStore := session.NewMemoryStore()
	loginSvc := login.NewLoginService(cfg, sessionStore)

	router.RouteResolver(cfg, tmpl, loginSvc, logger)
}
