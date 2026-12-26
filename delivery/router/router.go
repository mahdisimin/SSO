package router

import (
	"SSO/config"
	"SSO/delivery/handler"
	authHandler "SSO/delivery/handler/auth"
	"SSO/delivery/handler/client"
	"SSO/delivery/httperr"
	mv "SSO/delivery/middleware"
	"SSO/keys"
	"SSO/services"
	authSvc "SSO/services/auth"
	clientSvc "SSO/services/client"
	"SSO/services/code"
	"SSO/services/token"
	"html/template"
	"log"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func RouteResolver(cfg config.Config, issuer services.IssuerStruct, jwks keys.JWKs, tmpl *template.Template, auth authSvc.AuthService, cln *clientSvc.ClnSvc, code *code.CodeSvc, logger *slog.Logger, tokenSvc *token.TokenSvc) {

	e := echo.New()
	e.Logger = logger
	e.Use(middleware.RequestLogger())
	e.Use(middleware.RequestID())
	e.Use(mv.ServedBy(cfg.InstanceID))
	e.Use(mv.SetRequestID())
	e.HTTPErrorHandler = httperr.ErrorHandler()
	e.GET(".well-known/openid-configuration", handler.DefineIssuerHandler(issuer))
	e.GET("/.well-known/jwks.json", handler.JWKsHandler(jwks))
	e.GET("/login", authHandler.LoginPageHandler(tmpl))
	e.POST("/login", authHandler.LoginHandler(auth, cfg, tmpl))
	e.GET("/me", authHandler.CheckSessionHandler(auth, tmpl))
	e.POST("/logout", authHandler.LogoutHandler(auth, cfg))
	e.GET("/healthz", func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	e.GET("/authorize", client.AuthorizeClientHandler(cln, &auth, code, tmpl, cfg))
	e.POST("/token", client.AuthenticateClientHandler(cln, code, tokenSvc))
	log.Printf("server listening on port %s ... \n", cfg.IssuerPort)

	log.Fatal(e.Start(":" + cfg.IssuerPort))
}
