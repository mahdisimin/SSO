package router

import (
	"SSO/apps/sampleapp/config"
	"SSO/apps/sampleapp/delivery/handler"
	"SSO/apps/sampleapp/services/login"
	"html/template"
	"log"
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func RouteResolver(cfg config.Config, tmpl *template.Template, loginSvc *login.LoginSvc, logger *slog.Logger) {

	e := echo.New()
	e.Logger = logger
	e.Use(middleware.RequestLogger())
	e.GET("/", handler.HomeHandler(loginSvc, cfg, tmpl))
	e.GET("/login", handler.LoginHandler(loginSvc, cfg, tmpl))
	e.GET("/callback", handler.CallbackHandler(loginSvc, cfg, tmpl))
	e.POST("/items", handler.AddItemHandler(loginSvc, cfg))
	e.POST("/logout", handler.LogoutHandler(loginSvc, cfg))
	log.Printf("%s listening on port %s ... \n", cfg.AppName, cfg.AppPort)

	if err := e.Start(":" + cfg.AppPort); err != nil {
		log.Fatal("server stopped : ", err)
	}
}
